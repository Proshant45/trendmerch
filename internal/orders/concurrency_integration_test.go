package orders

import (
	"context"
	"errors"
	"os"
	"sync"
	"testing"
	"time"

	"gorm.io/gorm"

	"trendmerch-api/internal/catalog"
	"trendmerch-api/internal/drops"
	commandidempotency "trendmerch-api/internal/idempotency"
	"trendmerch-api/internal/inventory"
)

func TestReadyStockPublicationUsesDefaultInventoryAndActiveDropTerms(t *testing.T) {
	if os.Getenv("RUN_INTEGRATION") != "1" {
		t.Skip("set RUN_INTEGRATION=1 to run PostgreSQL integration tests")
	}
	db := startMigratedOrdersDatabase(t)
	categoryID := "01980b53-aeaa-7000-8000-000000000911"
	productID := "01980b53-aeaa-7000-8000-000000000912"
	variantID := "01980b53-aeaa-7000-8000-000000000913"
	otherLocationID := "01980b53-aeaa-7000-8000-000000000914"
	if err := db.Exec("INSERT INTO categories (id,name,slug) VALUES (?,'Modes','mode-guards')", categoryID).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec("INSERT INTO products (id,category_id,name,slug,base_price,status,selling_mode) VALUES (?,?,'Mode Product','mode-product',50000,'active','unavailable')", productID, categoryID).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec("INSERT INTO product_variants (id,product_id,sku,size,color_name,active) VALUES (?,?,'MODE-1','M','Black',true)", variantID, productID).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec("INSERT INTO inventory_locations (id,code,name) VALUES (?,'OTHER','Other')", otherLocationID).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec("INSERT INTO inventory_balances (variant_id,location_id,on_hand_quantity,reserved_quantity) VALUES (?,?,5,0)", variantID, otherLocationID).Error; err != nil {
		t.Fatal(err)
	}
	repo := catalog.NewRepository(db)
	if err := repo.SetProductSellingMode(t.Context(), productID, "ready_stock"); !errors.Is(err, catalog.ErrReadyStockUnavailable) {
		t.Fatalf("non-default stock published product: %v", err)
	}
	if err := db.Exec("INSERT INTO inventory_balances (variant_id,location_id,on_hand_quantity,reserved_quantity) VALUES (?,?,2,0)", variantID, inventory.DefaultLocationID).Error; err != nil {
		t.Fatal(err)
	}
	if err := repo.SetProductSellingMode(t.Context(), productID, "ready_stock"); err != nil {
		t.Fatalf("default stock publication failed: %v", err)
	}

	now, closeAt := time.Now().UTC(), time.Now().UTC().Add(time.Hour)
	dropID := "01980b53-aeaa-7000-8000-000000000915"
	termID := "01980b53-aeaa-7000-8000-000000000916"
	termProductID := "01980b53-aeaa-7000-8000-000000000917"
	if err := db.Exec("INSERT INTO drops (id,code,name,slug,status,starts_at,closes_at,active_terms_version) VALUES (?,'MODE-DROP','Mode Drop','mode-drop','scheduled',?,?,1)", dropID, now, closeAt).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec("INSERT INTO drop_term_versions (id,drop_id,version,state,starts_at,closes_at,estimated_delivery_start,estimated_delivery_end,payment_rule,correction_window_minutes) VALUES (?,?,1,'scheduled',?,?,CURRENT_DATE+2,CURRENT_DATE+4,'advance_required',1440)", termID, dropID, now, closeAt).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Exec("INSERT INTO drop_term_products (id,term_version_id,product_id,production_minimum,product_name_snapshot) VALUES (?,?,?,1,'Mode Product')", termProductID, termID, productID).Error; err != nil {
		t.Fatal(err)
	}
	if err := repo.SetProductSellingMode(t.Context(), productID, "unavailable"); !errors.Is(err, catalog.ErrDropCatalogCommitted) {
		t.Fatalf("active term commitment was bypassed: %v", err)
	}
}

// concurrentResults starts both operations before either can cross the barrier.
// It intentionally uses separate GORM sessions so PostgreSQL, not a shared test
// transaction, determines lock and uniqueness behavior.
func concurrentResults(first, second func(ready func()) error) (error, error) {
	barrier := make(chan struct{})
	var arrived sync.WaitGroup
	arrived.Add(2)
	run := func(operation func(ready func()) error) <-chan error {
		result := make(chan error, 1)
		go func() {
			result <- operation(func() {
				arrived.Done()
				<-barrier
			})
		}()
		return result
	}
	firstResult := run(first)
	secondResult := run(second)
	arrived.Wait()
	close(barrier)
	return <-firstResult, <-secondResult
}

type integrationCustomerReader struct{ customer CustomerInfo }

func (r integrationCustomerReader) GetCustomer(context.Context, string) (*CustomerInfo, error) {
	return &r.customer, nil
}
func (r integrationCustomerReader) GetOrCreateByPhone(context.Context, string, string) (*CustomerInfo, error) {
	return &r.customer, nil
}

func TestPreorderCheckoutAndCloseCommandsSerializeOnDrop(t *testing.T) {
	if os.Getenv("RUN_INTEGRATION") != "1" {
		t.Skip("set RUN_INTEGRATION=1 to run PostgreSQL integration tests")
	}
	db := startMigratedOrdersDatabase(t)
	now, closeAt := time.Now().UTC().Add(-time.Hour), time.Now().UTC().Add(time.Hour)
	categoryID, productID := "01980b53-aeaa-7000-8000-000000000921", "01980b53-aeaa-7000-8000-000000000922"
	variantID, customerID := "01980b53-aeaa-7000-8000-000000000923", "01980b53-aeaa-7000-8000-000000000924"
	dropID, termID := "01980b53-aeaa-7000-8000-000000000925", "01980b53-aeaa-7000-8000-000000000926"
	termProductID, termVariantID := "01980b53-aeaa-7000-8000-000000000927", "01980b53-aeaa-7000-8000-000000000928"
	statements := []struct {
		query string
		args  []any
	}{
		{"INSERT INTO categories (id,name,slug) VALUES (?,'Race','race-checkout')", []any{categoryID}},
		{"INSERT INTO products (id,category_id,name,slug,base_price,status,selling_mode) VALUES (?,?,'Race Preorder','race-preorder',50000,'active','preorder')", []any{productID, categoryID}},
		{"INSERT INTO product_variants (id,product_id,sku,size,color_name,active) VALUES (?,?,'RACE-M','M','Black',true)", []any{variantID, productID}},
		{"INSERT INTO customers (id,name,phone_raw,phone_normalized,email) VALUES (?,'Race Customer','01712345678','+8801712345678','race@example.com')", []any{customerID}},
		{"INSERT INTO drops (id,code,name,slug,status,starts_at,closes_at,payment_rule,active_terms_version) VALUES (?,'RACE-CMD','Race Command','race-command','live',?,?,'advance_required',1)", []any{dropID, now, closeAt}},
		{"INSERT INTO drop_term_versions (id,drop_id,version,state,starts_at,closes_at,estimated_delivery_start,estimated_delivery_end,payment_rule,correction_window_minutes) VALUES (?,?,1,'active',?,?,CURRENT_DATE+2,CURRENT_DATE+4,'advance_required',1440)", []any{termID, dropID, now, closeAt}},
		{"INSERT INTO drop_term_products (id,term_version_id,product_id,production_minimum,product_name_snapshot) VALUES (?,?,?,1,'Race Preorder')", []any{termProductID, termID, productID}},
		{"INSERT INTO drop_term_variants (id,term_product_id,variant_id,sku_snapshot,preorder_price,required_advance) VALUES (?,?,?,'RACE-M',55000,25000)", []any{termVariantID, termProductID, variantID}},
		{"INSERT INTO manual_payment_methods (method,enabled,display_label,destination,instructions) VALUES ('bkash_manual',true,'bKash','01700000000','Send Money') ON CONFLICT (method) DO UPDATE SET enabled=true,destination=EXCLUDED.destination", nil},
	}
	for _, statement := range statements {
		if err := db.Exec(statement.query, statement.args...).Error; err != nil {
			t.Fatal(err)
		}
	}
	customer := CustomerInfo{ID: customerID, Name: "Race Customer", PhoneRaw: "01712345678", PhoneNormalized: "+8801712345678", Email: "race@example.com"}
	service := NewService(NewRepository(db), NewCatalogProductReader(catalog.NewRepository(db)), NewDropCampaignReader(drops.NewRepository(db)), integrationCustomerReader{customer}, NewPostgresTransactionRunner(db))
	lifecycle := drops.NewLifecycleService(drops.NewRepository(db), nil, drops.NewLifecycleStore(db))
	request := CreatePreorderCheckoutRequest{CustomerName: customer.Name, DeliveryAddress: "Dhaka", District: "Dhaka", DeliveryZone: DeliveryZoneInsideDhaka, PrimaryPaymentMethod: PaymentMethodManualBKash, Items: []CreateOrderItemRequest{{ProductID: productID, VariantID: variantID, DropID: dropID, Quantity: 1}}}
	checkoutErr, closeErr := concurrentResults(
		func(ready func()) error {
			ready()
			_, err := service.CreatePreorderCheckout(t.Context(), customerID, "checkout-vs-close", request)
			return err
		},
		func(ready func()) error {
			ready()
			_, err := lifecycle.CloseEarly(t.Context(), dropID, "race test", "close-vs-checkout", drops.LifecycleActor{Type: "admin"})
			return err
		},
	)
	if closeErr != nil {
		t.Fatalf("close command failed: %v", closeErr)
	}
	if checkoutErr != nil && !errors.Is(checkoutErr, ErrDropNotLive) {
		t.Fatalf("unexpected checkout error: %v", checkoutErr)
	}
	var orders, invoices int64
	if err := db.Model(&Order{}).Where("order_type='preorder'").Count(&orders).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Table("financial_documents").Where("document_type='invoice'").Count(&invoices).Error; err != nil {
		t.Fatal(err)
	}
	if checkoutErr == nil && (orders != 1 || invoices != 1) {
		t.Fatalf("checkout winner must commit order and invoice once: orders=%d invoices=%d", orders, invoices)
	}
	if errors.Is(checkoutErr, ErrDropNotLive) && (orders != 0 || invoices != 0) {
		t.Fatalf("close winner left checkout writes: orders=%d invoices=%d", orders, invoices)
	}
}

func TestPreorderDropLockDefinesCheckoutCloseOrdering(t *testing.T) {
	if os.Getenv("RUN_INTEGRATION") != "1" {
		t.Skip("set RUN_INTEGRATION=1 to run PostgreSQL integration tests")
	}
	db := startMigratedOrdersDatabase(t)
	now := time.Now().UTC()
	closeAt := now.Add(time.Hour)
	drop := drops.Drop{Code: "RACE-DROP", Name: "Race Drop", Slug: "race-drop", Status: drops.DropStatusLive, StartsAt: &now, ClosesAt: &closeAt, PaymentRule: drops.PaymentRuleAdvanceRequired}
	if err := db.Create(&drop).Error; err != nil {
		t.Fatal(err)
	}

	locked := make(chan struct{})
	release := make(chan struct{})
	checkoutDone := make(chan error, 1)
	go func() {
		checkoutDone <- db.Transaction(func(tx *gorm.DB) error {
			lockedDrop, err := drops.NewRepository(tx).(*drops.SQLRepository).FindDropByIDForUpdate(t.Context(), drop.ID)
			if err != nil {
				return err
			}
			if lockedDrop.Status != drops.DropStatusLive {
				return ErrDropNotLive
			}
			close(locked)
			<-release
			order := Order{OrderNumber: "TM-RACE-DROP", CustomerName: "Race", CustomerPhoneRaw: "01712345678", CustomerPhoneNormalized: "+8801712345678", DeliveryAddress: "Dhaka", DeliveryZone: DeliveryZoneInsideDhaka, OrderType: OrderTypePreorder, Subtotal: 10000, Total: 10000, AmountDue: 10000, PaymentPlan: PaymentPlanFullPrepaid, OrderStatus: OrderStatusPendingConfirmation}
			return tx.Create(&order).Error
		})
	}()
	<-locked
	closeDone := make(chan error, 1)
	go func() {
		closeDone <- db.Model(&drops.Drop{}).Where("id = ?", drop.ID).Update("status", drops.DropStatusClosed).Error
	}()
	close(release)
	if err := <-checkoutDone; err != nil {
		t.Fatal(err)
	}
	if err := <-closeDone; err != nil {
		t.Fatal(err)
	}

	var count int64
	if err := db.Model(&Order{}).Where("order_number = ?", "TM-RACE-DROP").Count(&count).Error; err != nil || count != 1 {
		t.Fatalf("checkout winning lock must commit once: count=%d err=%v", count, err)
	}

	closedFirst := drops.Drop{Code: "RACE-CLOSED", Name: "Closed First", Slug: "closed-first", Status: drops.DropStatusClosed, StartsAt: &now, ClosesAt: &closeAt, PaymentRule: drops.PaymentRuleAdvanceRequired}
	if err := db.Create(&closedFirst).Error; err != nil {
		t.Fatal(err)
	}
	err := db.Transaction(func(tx *gorm.DB) error {
		lockedDrop, err := drops.NewRepository(tx).(*drops.SQLRepository).FindDropByIDForUpdate(t.Context(), closedFirst.ID)
		if err != nil {
			return err
		}
		if lockedDrop.Status != drops.DropStatusLive {
			return ErrDropNotLive
		}
		return errors.New("unexpected live drop")
	})
	if !errors.Is(err, ErrDropNotLive) {
		t.Fatalf("expected closed drop rejection, got %v", err)
	}
}

func TestConcurrentIdenticalIdempotencyCommandsReplay(t *testing.T) {
	if os.Getenv("RUN_INTEGRATION") != "1" {
		t.Skip("set RUN_INTEGRATION=1 to run PostgreSQL integration tests")
	}
	db := startMigratedOrdersDatabase(t)
	resourceID := "01980b53-aeaa-7000-8000-000000000901"
	var connectionIDsMu sync.Mutex
	connectionIDs := map[int]bool{}

	insert := func(ready func()) error {
		return db.Transaction(func(tx *gorm.DB) error {
			var connectionID int
			if err := tx.Raw("SELECT pg_backend_pid()").Scan(&connectionID).Error; err != nil {
				return err
			}
			connectionIDsMu.Lock()
			connectionIDs[connectionID] = true
			connectionIDsMu.Unlock()
			ready()
			if err := commandidempotency.Lock(t.Context(), tx, "checkout", "concurrent-identical-checkout"); err != nil {
				return err
			}
			record := checkoutIdempotencyRecord{Key: "concurrent-identical-checkout", Operation: "checkout.create", RequestHash: "same-request", ResourceID: &resourceID}
			var existing checkoutIdempotencyRecord
			err := tx.Where("key = ?", record.Key).First(&existing).Error
			if err == nil {
				if existing.Operation != record.Operation || existing.RequestHash != record.RequestHash || existing.ResourceID == nil || *existing.ResourceID != resourceID {
					return errors.New("idempotency replay mismatch")
				}
				return nil
			}
			if !errors.Is(err, gorm.ErrRecordNotFound) {
				return err
			}
			return tx.Create(&record).Error
		})
	}

	firstErr, secondErr := concurrentResults(insert, insert)
	if firstErr != nil || secondErr != nil {
		t.Fatalf("expected both identical commands to succeed/replay, got first=%v second=%v", firstErr, secondErr)
	}
	if len(connectionIDs) != 2 {
		t.Fatalf("expected two PostgreSQL connections, got backend pids %#v", connectionIDs)
	}
}

func TestConcurrentConflictingIdempotencyCommandIsRejected(t *testing.T) {
	if os.Getenv("RUN_INTEGRATION") != "1" {
		t.Skip("set RUN_INTEGRATION=1 to run PostgreSQL integration tests")
	}
	db := startMigratedOrdersDatabase(t)
	resourceID := "01980b53-aeaa-7000-8000-000000000902"
	run := func(hash string) func(func()) error {
		return func(ready func()) error {
			return db.Transaction(func(tx *gorm.DB) error {
				ready()
				if err := commandidempotency.Lock(t.Context(), tx, "checkout", "concurrent-conflict"); err != nil {
					return err
				}
				var prior checkoutIdempotencyRecord
				err := tx.Where("key = ?", "concurrent-conflict").First(&prior).Error
				if err == nil {
					if prior.RequestHash != hash {
						return inventory.ErrIdempotencyConflict
					}
					return nil
				}
				if !errors.Is(err, gorm.ErrRecordNotFound) {
					return err
				}
				return tx.Create(&checkoutIdempotencyRecord{Key: "concurrent-conflict", Operation: "checkout.create", RequestHash: hash, ResourceID: &resourceID}).Error
			})
		}
	}
	firstErr, secondErr := concurrentResults(run("request-a"), run("request-b"))
	if (firstErr == nil) == (secondErr == nil) {
		t.Fatalf("expected one winner and one conflict: first=%v second=%v", firstErr, secondErr)
	}
	if firstErr != nil && !errors.Is(firstErr, inventory.ErrIdempotencyConflict) {
		t.Fatalf("unexpected first error: %v", firstErr)
	}
	if secondErr != nil && !errors.Is(secondErr, inventory.ErrIdempotencyConflict) {
		t.Fatalf("unexpected second error: %v", secondErr)
	}
}

func TestIdempotencyLockReleasesAfterRollback(t *testing.T) {
	if os.Getenv("RUN_INTEGRATION") != "1" {
		t.Skip("set RUN_INTEGRATION=1 to run PostgreSQL integration tests")
	}
	db := startMigratedOrdersDatabase(t)
	sentinel := errors.New("rollback")
	err := db.Transaction(func(tx *gorm.DB) error {
		if err := commandidempotency.Lock(t.Context(), tx, "checkout", "rollback-retry"); err != nil {
			return err
		}
		return sentinel
	})
	if !errors.Is(err, sentinel) {
		t.Fatalf("expected rollback sentinel, got %v", err)
	}
	if err := db.Transaction(func(tx *gorm.DB) error {
		return commandidempotency.Lock(t.Context(), tx, "checkout", "rollback-retry")
	}); err != nil {
		t.Fatalf("retry after rollback failed: %v", err)
	}
}

func TestIdempotencyWaiterCanRetryAfterTimeout(t *testing.T) {
	if os.Getenv("RUN_INTEGRATION") != "1" {
		t.Skip("set RUN_INTEGRATION=1 to run PostgreSQL integration tests")
	}
	db := startMigratedOrdersDatabase(t)
	locked := make(chan struct{})
	release := make(chan struct{})
	holder := make(chan error, 1)
	go func() {
		holder <- db.Transaction(func(tx *gorm.DB) error {
			if err := commandidempotency.Lock(t.Context(), tx, commandidempotency.ScopeCheckout, "timeout-retry"); err != nil {
				return err
			}
			close(locked)
			<-release
			return nil
		})
	}()
	<-locked
	waiterCtx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer cancel()
	err := db.WithContext(waiterCtx).Transaction(func(tx *gorm.DB) error {
		return commandidempotency.Lock(waiterCtx, tx, commandidempotency.ScopeCheckout, "timeout-retry")
	})
	if err == nil {
		t.Fatal("expected waiting command to time out")
	}
	close(release)
	if err := <-holder; err != nil {
		t.Fatal(err)
	}
	if err := db.Transaction(func(tx *gorm.DB) error {
		return commandidempotency.Lock(t.Context(), tx, commandidempotency.ScopeCheckout, "timeout-retry")
	}); err != nil {
		t.Fatalf("retry after timeout failed: %v", err)
	}
}

func TestPendingEditCannotOverwriteConfirmation(t *testing.T) {
	if os.Getenv("RUN_INTEGRATION") != "1" {
		t.Skip("set RUN_INTEGRATION=1 to run PostgreSQL integration tests")
	}
	db := startMigratedOrdersDatabase(t)
	order := Order{
		OrderNumber: "TM-RACE-EDIT", CustomerName: "Before", CustomerPhoneRaw: "01712345678",
		CustomerPhoneNormalized: "+8801712345678", DeliveryAddress: "Dhaka", DeliveryZone: DeliveryZoneInsideDhaka,
		OrderType: OrderTypeReadyStock, Subtotal: 10000, Total: 10000, AmountDue: 10000,
		PaymentPlan: PaymentPlanCODOnly, OrderStatus: OrderStatusPendingConfirmation,
	}
	if err := db.Create(&order).Error; err != nil {
		t.Fatal(err)
	}

	var stale Order
	if err := db.First(&stale, "id = ?", order.ID).Error; err != nil {
		t.Fatal(err)
	}
	if err := db.Model(&Order{}).Where("id = ?", order.ID).Update("order_status", OrderStatusConfirmed).Error; err != nil {
		t.Fatal(err)
	}
	stale.CustomerName = "Edited after confirmation"
	if err := NewRepository(db).UpdatePendingOrder(t.Context(), &stale); !errors.Is(err, ErrOrderNotModifiable) {
		t.Fatalf("expected not modifiable conflict, got %v", err)
	}

	var final Order
	if err := db.First(&final, "id = ?", order.ID).Error; err != nil {
		t.Fatal(err)
	}
	if final.OrderStatus != OrderStatusConfirmed || final.CustomerName != "Before" {
		t.Fatalf("confirmation was overwritten: status=%s name=%q", final.OrderStatus, final.CustomerName)
	}
}

func TestConcurrentOrderEditAndConfirmationPreserveOneSerializableOutcome(t *testing.T) {
	if os.Getenv("RUN_INTEGRATION") != "1" {
		t.Skip("set RUN_INTEGRATION=1 to run PostgreSQL integration tests")
	}
	db := startMigratedOrdersDatabase(t)
	order := Order{
		OrderNumber: "TM-RACE-COMMANDS", CustomerName: "Before", CustomerPhoneRaw: "01712345678",
		CustomerPhoneNormalized: "+8801712345678", DeliveryAddress: "Dhaka", DeliveryZone: DeliveryZoneInsideDhaka,
		OrderType: OrderTypeReadyStock, Subtotal: 10000, Total: 10000, AmountDue: 10000,
		PaymentPlan: PaymentPlanCODOnly, OrderStatus: OrderStatusPendingConfirmation,
	}
	if err := db.Create(&order).Error; err != nil {
		t.Fatal(err)
	}
	service := NewService(NewRepository(db), NewCatalogProductReader(nil), newFakeDropReader(), newFakeCustomerReader(), NewPostgresTransactionRunner(db))
	lifecycle := NewReadyStockLifecycle(db)

	editErr, confirmErr := concurrentResults(
		func(ready func()) error {
			ready()
			_, err := service.UpdateOrder(t.Context(), order.ID, UpdateOrderRequest{CustomerName: strPtr("Edited")})
			return err
		},
		func(ready func()) error {
			ready()
			_, err := lifecycle.Confirm(t.Context(), order.ID, "confirm-vs-edit", LifecycleActor{Type: "admin"})
			return err
		},
	)
	if confirmErr != nil {
		t.Fatalf("confirmation failed: %v", confirmErr)
	}
	if editErr != nil && !errors.Is(editErr, ErrOrderNotModifiable) {
		t.Fatalf("unexpected edit error: %v", editErr)
	}
	var final Order
	if err := db.First(&final, "id = ?", order.ID).Error; err != nil {
		t.Fatal(err)
	}
	if final.OrderStatus != OrderStatusConfirmed {
		t.Fatalf("expected confirmed order, got %s", final.OrderStatus)
	}
	if editErr == nil && final.CustomerName != "Edited" {
		t.Fatalf("successful edit was lost: %q", final.CustomerName)
	}
	if errors.Is(editErr, ErrOrderNotModifiable) && final.CustomerName != "Before" {
		t.Fatalf("rejected edit mutated the order: %q", final.CustomerName)
	}
}
