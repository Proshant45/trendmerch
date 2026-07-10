package orders

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
	postgresgorm "gorm.io/driver/postgres"
	"gorm.io/gorm"

	"trendmerch-api/internal/catalog"
)

func TestOrderInventoryAndNumberingIntegration(t *testing.T) {
	if os.Getenv("RUN_INTEGRATION") != "1" {
		t.Skip("set RUN_INTEGRATION=1 to run PostgreSQL integration tests")
	}
	db := startMigratedOrdersDatabase(t)
	ctx := t.Context()

	categoryID := "01980b53-aeaa-7000-8000-000000000001"
	productID := "01980b53-aeaa-7000-8000-000000000002"
	variantID := "01980b53-aeaa-7000-8000-000000000003"
	if err := db.Exec("INSERT INTO categories (id, name, slug) VALUES (?, 'Tees', 'tees')", categoryID).Error; err != nil {
		t.Fatalf("seed catalog: %v", err)
	}
	if err := db.Exec("INSERT INTO products (id, category_id, name, slug, base_price, status) VALUES (?, ?, 'Last Tee', 'last-tee', 500, 'active')", productID, categoryID).Error; err != nil {
		t.Fatalf("seed product: %v", err)
	}
	if err := db.Exec("INSERT INTO product_variants (id, product_id, size, color_name, stock_quantity) VALUES (?, ?, 'L', 'Black', 1)", variantID, productID).Error; err != nil {
		t.Fatalf("seed variant: %v", err)
	}

	repo := NewRepository(db)
	datePrefix := time.Now().In(time.FixedZone("BDT", 6*3600)).Format("060102")
	existingSuffixes := []int{1, 3}
	for i := 1; i <= 2; i++ {
		variant := variantID
		order := &Order{
			OrderNumber: fmt.Sprintf("TM-%s-%04d", datePrefix, existingSuffixes[i-1]), CustomerName: "Customer",
			CustomerPhoneRaw: "01712345678", CustomerPhoneNormalized: "+8801712345678",
			DeliveryAddress: "Dhaka", DeliveryZone: DeliveryZoneInsideDhaka,
			OrderType: OrderTypeReadyStock, Subtotal: 500, DeliveryCharge: 80,
			Total: 580, AmountDue: 580, PaymentPlan: PaymentPlanCODOnly,
			Items: []OrderItem{{
				ProductID: &productID, VariantID: &variant, ProductNameSnapshot: "Last Tee",
				UnitPrice: 500, Quantity: 1, LineTotal: 500, FulfillmentType: "stock",
			}},
		}
		if err := repo.CreateOrder(ctx, order); err != nil {
			t.Fatalf("create order %d: %v", i, err)
		}
	}

	service := NewService(repo, NewCatalogProductReader(catalog.NewRepository(db)), newFakeDropReader(), newFakeCustomerReader(), NewPostgresTransactionRunner(db))
	var orders []Order
	if err := db.Order("order_number").Find(&orders).Error; err != nil {
		t.Fatalf("list seeded orders: %v", err)
	}

	start := make(chan struct{})
	results := make(chan error, len(orders))
	var wg sync.WaitGroup
	for i := range orders {
		wg.Add(1)
		go func(orderID string) {
			defer wg.Done()
			<-start
			_, err := service.UpdateOrderStatus(ctx, orderID, UpdateOrderStatusRequest{Status: OrderStatusConfirmed})
			results <- err
		}(orders[i].ID)
	}
	close(start)
	wg.Wait()
	close(results)

	succeeded, outOfStock := 0, 0
	for err := range results {
		switch {
		case err == nil:
			succeeded++
		case errors.Is(err, ErrInsufficientStock):
			outOfStock++
		default:
			t.Fatalf("unexpected confirmation result: %v", err)
		}
	}
	if succeeded != 1 || outOfStock != 1 {
		t.Fatalf("expected one confirmation and one stock rejection, got success=%d stock_rejection=%d", succeeded, outOfStock)
	}

	var variant catalog.ProductVariant
	if err := db.First(&variant, "id = ?", variantID).Error; err != nil {
		t.Fatalf("reload variant: %v", err)
	}
	if variant.StockQuantity != 1 || variant.ReservedQuantity != 1 {
		t.Fatalf("expected stock/reserved 1/1, got %d/%d", variant.StockQuantity, variant.ReservedQuantity)
	}
	var confirmed int64
	if err := db.Model(&Order{}).Where("order_status = ?", OrderStatusConfirmed).Count(&confirmed).Error; err != nil {
		t.Fatalf("count confirmed orders: %v", err)
	}
	if confirmed != 1 {
		t.Fatalf("expected exactly one confirmed order, got %d", confirmed)
	}
	var confirmedOrder Order
	if err := db.Where("order_status = ?", OrderStatusConfirmed).First(&confirmedOrder).Error; err != nil {
		t.Fatalf("load confirmed order: %v", err)
	}
	for _, status := range []string{OrderStatusProcessing, OrderStatusReadyToShip, OrderStatusShipped} {
		if _, err := service.UpdateOrderStatus(ctx, confirmedOrder.ID, UpdateOrderStatusRequest{Status: status}); err != nil {
			t.Fatalf("transition confirmed order to %s: %v", status, err)
		}
	}
	if err := db.First(&variant, "id = ?", variantID).Error; err != nil {
		t.Fatalf("reload shipped variant: %v", err)
	}
	if variant.StockQuantity != 0 || variant.ReservedQuantity != 0 {
		t.Fatalf("expected shipped stock/reserved 0/0, got %d/%d", variant.StockQuantity, variant.ReservedQuantity)
	}

	const allocations = 12
	numbers := make(chan string, allocations)
	errorsByAllocation := make(chan error, allocations)
	start = make(chan struct{})
	for i := 0; i < allocations; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			number, err := repo.NextOrderNumber(ctx)
			if err != nil {
				errorsByAllocation <- err
				return
			}
			numbers <- number
		}()
	}
	close(start)
	wg.Wait()
	close(numbers)
	close(errorsByAllocation)
	for err := range errorsByAllocation {
		t.Fatalf("allocate order number: %v", err)
	}
	unique := make(map[string]struct{}, allocations)
	for number := range numbers {
		unique[number] = struct{}{}
	}
	if len(unique) != allocations {
		t.Fatalf("expected %d unique concurrent order numbers, got %d: %v", allocations, len(unique), unique)
	}
	for suffix := 4; suffix < 4+allocations; suffix++ {
		expected := fmt.Sprintf("TM-%s-%04d", datePrefix, suffix)
		if _, ok := unique[expected]; !ok {
			t.Fatalf("expected sparse bootstrap to allocate %s; got %v", expected, unique)
		}
	}
}

func startMigratedOrdersDatabase(t *testing.T) *gorm.DB {
	t.Helper()
	ctx := context.Background()
	container, err := postgres.Run(ctx, "postgres:16-alpine",
		postgres.WithDatabase("trendmerch_test"),
		postgres.WithUsername("trendmerch"),
		postgres.WithPassword("test-password"),
		testcontainers.WithWaitStrategy(wait.ForLog("database system is ready to accept connections").WithOccurrence(2).WithStartupTimeout(30*time.Second)),
	)
	if err != nil {
		t.Fatalf("start postgres: %v", err)
	}
	t.Cleanup(func() {
		if err := testcontainers.TerminateContainer(container); err != nil {
			t.Errorf("terminate postgres: %v", err)
		}
	})
	connectionString, err := container.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatalf("postgres connection string: %v", err)
	}
	db, err := gorm.Open(postgresgorm.Open(connectionString), &gorm.Config{})
	if err != nil {
		t.Fatalf("connect postgres: %v", err)
	}
	applyTestMigrations(t, db)
	return db
}

func applyTestMigrations(t *testing.T, db *gorm.DB) {
	t.Helper()
	paths, err := filepath.Glob(filepath.Join("..", "..", "db", "migrations", "*.sql"))
	if err != nil {
		t.Fatalf("find migrations: %v", err)
	}
	sort.Strings(paths)
	for _, path := range paths {
		contents, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read migration %s: %v", path, err)
		}
		up := strings.SplitN(string(contents), "-- +goose Down", 2)[0]
		up = strings.TrimPrefix(up, "-- +goose Up")
		if err := db.Exec(up).Error; err != nil {
			t.Fatalf("apply migration %s: %v", filepath.Base(path), err)
		}
	}
}
