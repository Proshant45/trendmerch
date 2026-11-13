package server

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
	postgresgorm "gorm.io/driver/postgres"
	"gorm.io/gorm"

	"trendmerch-api/internal/admin"
	"trendmerch-api/internal/auth"
	"trendmerch-api/internal/catalog"
	"trendmerch-api/internal/customer"
	"trendmerch-api/internal/drops"
	"trendmerch-api/internal/inventory"
	"trendmerch-api/internal/orders"
	"trendmerch-api/internal/reviews"
)

type integrationDatabase struct{ db *gorm.DB }

func (d integrationDatabase) Health() map[string]string { return map[string]string{"status": "up"} }
func (d integrationDatabase) Close() error              { return nil }
func (d integrationDatabase) DB() *gorm.DB              { return d.db }

func TestInventoryAndVariantMerchandisingHTTP(t *testing.T) {
	if os.Getenv("RUN_INTEGRATION") != "1" {
		t.Skip("set RUN_INTEGRATION=1 to run PostgreSQL integration tests")
	}
	gin.SetMode(gin.TestMode)
	db := startServerIntegrationDatabase(t)
	ctx := t.Context()
	categoryID := "01980b53-aeaa-7000-8000-000000000071"
	productID := "01980b53-aeaa-7000-8000-000000000072"
	adminID := "01980b53-aeaa-7000-8000-000000000073"
	if err := db.Exec("INSERT INTO users(id,name,email,password_hash,role,status) VALUES (?,'Inventory Admin','inventory-admin@example.com','test','admin','active')", adminID).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec("INSERT INTO admin_permissions(user_id,permission) VALUES (?,'catalog.manage')", adminID).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec("INSERT INTO categories(id,name,slug,status) VALUES (?,'HTTP Catalog','http-catalog','active')", categoryID).Error; err != nil {
		t.Fatal(err)
	}
	repo := catalog.NewRepository(db)
	product := &catalog.Product{ID: productID, CategoryID: categoryID, ProductCode: "HTTPTEST", Name: "HTTP Product", Slug: "http-product", BasePrice: 50000, Status: catalog.ProductStatusDraft}
	if err := repo.CreateProduct(ctx, product); err != nil {
		t.Fatal(err)
	}
	variantID := product.Variants[0].ID

	s := &Server{inventoryHandler: inventory.NewHandler(inventory.NewService(inventory.NewSQLStore(db)), inventory.NewReadService(inventory.NewReadRepository(db)))}
	router := gin.New()
	router.Use(func(c *gin.Context) { c.Set("user_id", adminID); c.Next() })
	router.POST("/inventory/adjustments", s.inventoryHandler.Adjust)
	router.GET("/inventory/variants", s.inventoryHandler.Variants)
	router.GET("/inventory/reconciliation", s.inventoryHandler.Reconciliation)
	router.GET("/inventory/movements", s.inventoryHandler.Movements)
	router.GET("/inventory/reservations", s.inventoryHandler.Reservations)
	catalogHandler := catalog.NewHandler(catalog.NewService(repo))
	router.PUT("/variants/:id/merchandising", catalogHandler.UpdateVariantMerchandising)

	adjustment := []byte(`{"variant_id":"` + variantID + `","quantity_delta":5,"reason":"initial_stock"}`)
	req := httptest.NewRequest(http.MethodPost, "/inventory/adjustments", bytes.NewReader(adjustment))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Idempotency-Key", "http-initial-stock")
	response := httptest.NewRecorder()
	router.ServeHTTP(response, req)
	if response.Code != http.StatusOK {
		t.Fatalf("adjust inventory: status=%d body=%s", response.Code, response.Body.String())
	}

	for _, movement := range []struct {
		body string
		key  string
	}{
		{body: `{"variant_id":"` + variantID + `","quantity_delta":2,"reason":"restock","note":"Supplier receipt TM-42"}`, key: "http-restock"},
		{body: `{"variant_id":"` + variantID + `","quantity_delta":-1,"reason":"damage","note":"Print defect"}`, key: "http-damage"},
	} {
		req = httptest.NewRequest(http.MethodPost, "/inventory/adjustments", bytes.NewReader([]byte(movement.body)))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Idempotency-Key", movement.key)
		response = httptest.NewRecorder()
		router.ServeHTTP(response, req)
		if response.Code != http.StatusOK {
			t.Fatalf("post inventory movement: status=%d body=%s", response.Code, response.Body.String())
		}
	}

	response = httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/inventory/movements?reason=damage&direction=out&search=HTTPTEST&limit=1", nil))
	if response.Code != http.StatusOK {
		t.Fatalf("list inventory movements: status=%d body=%s", response.Code, response.Body.String())
	}
	var movements struct {
		Total int `json:"total"`
		Data  []struct {
			ProductName             string `json:"product_name"`
			SKU                     string `json:"sku"`
			LocationName            string `json:"location_name"`
			QuantityDelta           int    `json:"quantity_delta"`
			ResultingOnHandQuantity int    `json:"resulting_on_hand_quantity"`
			Reason                  string `json:"reason"`
			ActorName               string `json:"actor_name"`
			Note                    string `json:"note"`
		} `json:"data"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &movements); err != nil {
		t.Fatal(err)
	}
	if movements.Total != 1 || len(movements.Data) != 1 {
		t.Fatalf("unexpected movements page: %#v", movements)
	}
	listedMovement := movements.Data[0]
	if listedMovement.ProductName != "HTTP Product" || listedMovement.SKU == "" || listedMovement.LocationName != "Main" || listedMovement.QuantityDelta != -1 || listedMovement.ResultingOnHandQuantity != 6 || listedMovement.Reason != "damage" || listedMovement.ActorName != "Inventory Admin" || listedMovement.Note != "Print defect" {
		t.Fatalf("unexpected movement: %#v", listedMovement)
	}
	response = httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/inventory/movements?reason=made_up", nil))
	if response.Code != http.StatusBadRequest {
		t.Fatalf("invalid movement reason: status=%d body=%s", response.Code, response.Body.String())
	}

	orderID := "01980b53-aeaa-7000-8000-000000000074"
	orderItemID := "01980b53-aeaa-7000-8000-000000000075"
	reservationID := "01980b53-aeaa-7000-8000-000000000076"
	if err := db.Exec(`INSERT INTO orders(id,order_number,customer_name,customer_phone_raw,customer_phone_normalized,delivery_address,order_type,subtotal,total,amount_due,payment_plan) VALUES (?,'TM-INV-0001','Customer','01700000000','+8801700000000','Dhaka','ready_stock',50000,50000,50000,'cod_only')`, orderID).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec(`INSERT INTO order_items(id,order_id,product_id,variant_id,product_name_snapshot,variant_label_snapshot,unit_price,quantity,line_total,fulfillment_type) VALUES (?,?,?,?,?,'Default',50000,2,100000,'stock')`, orderItemID, orderID, productID, variantID, "HTTP Product").Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec(`INSERT INTO stock_reservations(id,order_item_id,variant_id,location_id,quantity,state,idempotency_key) VALUES (?,?,?,'00000000-0000-0000-0000-000000000001',2,'active','http-reservation')`, reservationID, orderItemID, variantID).Error; err != nil {
		t.Fatal(err)
	}

	response = httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/inventory/reservations?state=active&search=TM-INV", nil))
	if response.Code != http.StatusOK {
		t.Fatalf("list inventory reservations: status=%d body=%s", response.Code, response.Body.String())
	}
	var reservations struct {
		Total int `json:"total"`
		Data  []struct {
			OrderID      string `json:"order_id"`
			OrderNumber  string `json:"order_number"`
			ProductName  string `json:"product_name"`
			SKU          string `json:"sku"`
			LocationName string `json:"location_name"`
			Quantity     int    `json:"quantity"`
			State        string `json:"state"`
		} `json:"data"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &reservations); err != nil {
		t.Fatal(err)
	}
	if reservations.Total != 1 || len(reservations.Data) != 1 {
		t.Fatalf("unexpected reservations page: %#v", reservations)
	}
	listedReservation := reservations.Data[0]
	if listedReservation.OrderID != orderID || listedReservation.OrderNumber != "TM-INV-0001" || listedReservation.ProductName != "HTTP Product" || listedReservation.SKU == "" || listedReservation.LocationName != "Main" || listedReservation.Quantity != 2 || listedReservation.State != "active" {
		t.Fatalf("unexpected reservation: %#v", listedReservation)
	}
	response = httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/inventory/reservations?state=made_up", nil))
	if response.Code != http.StatusBadRequest {
		t.Fatalf("invalid reservation state: status=%d body=%s", response.Code, response.Body.String())
	}

	publicServer, token := newInventoryIntegrationServer(t, db, adminID)
	publicRouter := publicServer.RegisterRoutes()
	req = httptest.NewRequest(http.MethodGet, "/v1/admin/inventory/movements?limit=1", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	response = httptest.NewRecorder()
	publicRouter.ServeHTTP(response, req)
	if response.Code != http.StatusOK {
		t.Fatalf("protected inventory movement route: status=%d body=%s", response.Code, response.Body.String())
	}
	if err := db.Exec("DELETE FROM admin_permissions WHERE user_id=? AND permission='catalog.manage'", adminID).Error; err != nil {
		t.Fatal(err)
	}
	req = httptest.NewRequest(http.MethodGet, "/v1/admin/inventory/reservations", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	response = httptest.NewRecorder()
	publicRouter.ServeHTTP(response, req)
	if response.Code != http.StatusForbidden {
		t.Fatalf("inventory read without catalog permission: status=%d body=%s", response.Code, response.Body.String())
	}
	if err := db.Exec("UPDATE stock_reservations SET state='released',released_at=now() WHERE id=?", reservationID).Error; err != nil {
		t.Fatal(err)
	}

	response = httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/inventory/variants?limit=50", nil))
	if response.Code != http.StatusOK {
		t.Fatalf("inventory overview: status=%d body=%s", response.Code, response.Body.String())
	}
	var overview struct {
		Total int `json:"total"`
		Data  []struct {
			VariantID         string `json:"variant_id"`
			OnHandQuantity    int    `json:"on_hand_quantity"`
			AvailableQuantity int    `json:"available_quantity"`
		} `json:"data"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &overview); err != nil {
		t.Fatal(err)
	}
	if overview.Total != 1 || len(overview.Data) != 1 || overview.Data[0].VariantID != variantID || overview.Data[0].OnHandQuantity != 6 || overview.Data[0].AvailableQuantity != 6 {
		t.Fatalf("unexpected overview: %#v", overview)
	}

	merchandising := []byte(`{"price_override":60000,"active":true}`)
	req = httptest.NewRequest(http.MethodPut, "/variants/"+variantID+"/merchandising", bytes.NewReader(merchandising))
	req.Header.Set("Content-Type", "application/json")
	response = httptest.NewRecorder()
	router.ServeHTTP(response, req)
	if response.Code != http.StatusOK {
		t.Fatalf("variant merchandising: status=%d body=%s", response.Code, response.Body.String())
	}

	response = httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/inventory/reconciliation", nil))
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), `"discrepancies":[]`) {
		t.Fatalf("healthy reconciliation: status=%d body=%s", response.Code, response.Body.String())
	}
	if err := db.Exec("DELETE FROM inventory_balances WHERE variant_id = ?", variantID).Error; err != nil {
		t.Fatal(err)
	}
	response = httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/inventory/reconciliation", nil))
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), variantID) {
		t.Fatalf("missing-cache reconciliation: status=%d body=%s", response.Code, response.Body.String())
	}
}

func newInventoryIntegrationServer(t *testing.T, db *gorm.DB, adminID string) (*Server, string) {
	t.Helper()
	jwtManager, err := auth.NewJWTManager("inventory-integration-secret", time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	adminRepo := admin.NewRepository(db)
	adminService := admin.NewService(adminRepo)
	authService := auth.NewService(admin.NewAuthUserStore(adminRepo), jwtManager)
	customerRepo := customer.NewRepository(db)
	customerService := customer.NewService(customerRepo, customer.NewConsoleSender(), jwtManager)
	catalogRepo := catalog.NewRepository(db)
	catalogService := catalog.NewService(catalogRepo)
	dropsRepo := drops.NewRepository(db)
	dropsService := drops.NewService(dropsRepo, drops.NewCatalogProductReader(catalogRepo))
	ordersService := orders.NewService(orders.NewRepository(db), orders.NewCatalogProductReader(catalogRepo), orders.NewDropCampaignReader(dropsRepo), orders.NewCustomerReader(customerService), orders.NewPostgresTransactionRunner(db))
	ordersHandler := orders.NewCompleteReadyStockHandler(ordersService, orders.NewReadyStockLifecycle(db), orders.NewReadyStockFinancial(db), orders.NewReadyStockReturns(db))
	reviewsService := reviews.NewService(reviews.NewRepository(db), reviews.NewDbOrderVerifier(db), reviews.NewCustomerServiceProfileReader(customerService))
	token, err := jwtManager.Generate(auth.Principal{UserID: adminID, Email: "inventory-admin@example.com", Role: admin.UserRoleAdmin, Type: auth.PrincipalTypeAdmin, AuthVersion: 1})
	if err != nil {
		t.Fatal(err)
	}
	return &Server{
		db:               integrationDatabase{db: db},
		inventoryHandler: inventory.NewHandler(inventory.NewService(inventory.NewSQLStore(db)), inventory.NewReadService(inventory.NewReadRepository(db))),
		corsOrigins:      []string{"http://localhost"},
		authHandler:      auth.NewHandler(authService),
		adminHandler:     admin.NewHandler(adminService),
		catalogHandler:   catalog.NewHandler(catalogService),
		dropsHandler:     drops.NewHandler(dropsService),
		ordersHandler:    ordersHandler,
		customerHandler:  customer.NewHandler(customerService),
		reviewsHandler:   reviews.NewHandler(reviewsService),
		jwtManager:       jwtManager,
		authService:      authService,
	}, token
}

func startServerIntegrationDatabase(t *testing.T) *gorm.DB {
	t.Helper()
	ctx := context.Background()
	container, err := postgres.Run(ctx, "postgres:16-alpine", postgres.WithDatabase("trendmerch_test"), postgres.WithUsername("trendmerch"), postgres.WithPassword("test-password"), testcontainers.WithWaitStrategy(wait.ForLog("database system is ready to accept connections").WithOccurrence(2).WithStartupTimeout(30*time.Second)))
	if err != nil {
		t.Fatalf("start postgres: %v", err)
	}
	t.Cleanup(func() { _ = testcontainers.TerminateContainer(container) })
	connectionString, err := container.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		t.Fatal(err)
	}
	db, err := gorm.Open(postgresgorm.Open(connectionString), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
	}
	paths, err := filepath.Glob(filepath.Join("..", "..", "db", "migrations", "*.sql"))
	if err != nil {
		t.Fatal(err)
	}
	sort.Strings(paths)
	for _, path := range paths {
		contents, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		up := strings.TrimPrefix(strings.SplitN(string(contents), "-- +goose Down", 2)[0], "-- +goose Up")
		if err := db.Exec(up).Error; err != nil {
			t.Fatalf("apply migration %s: %v", filepath.Base(path), err)
		}
	}
	return db
}
