package orders

import (
	"context"
	"errors"
	"os"
	"sync"
	"testing"
	"time"

	"gorm.io/gorm"

	"trendmerch-api/internal/drops"
	commandidempotency "trendmerch-api/internal/idempotency"
	"trendmerch-api/internal/inventory"
)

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
