package orders

import (
	"errors"
	"os"
	"sync"
	"testing"

	"gorm.io/gorm"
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

func TestConcurrentIdenticalIdempotencyInsertCharacterizesUniqueFailure(t *testing.T) {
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
			record := checkoutIdempotencyRecord{Key: "concurrent-identical-checkout", Operation: "checkout.create", RequestHash: "same-request", ResourceID: &resourceID}
			var existing checkoutIdempotencyRecord
			err := tx.Where("key = ?", record.Key).First(&existing).Error
			if !errors.Is(err, gorm.ErrRecordNotFound) {
				return err
			}
			ready()
			return tx.Create(&record).Error
		})
	}

	// Characterization for Plan 009: one identical retry currently loses the
	// race with a raw uniqueness error instead of replaying the first result.
	firstErr, secondErr := concurrentResults(insert, insert)
	if (firstErr == nil) == (secondErr == nil) {
		t.Fatalf("expected exactly one successful insert, got first=%v second=%v", firstErr, secondErr)
	}
	if len(connectionIDs) != 2 {
		t.Fatalf("expected two PostgreSQL connections, got backend pids %#v", connectionIDs)
	}
}

func TestPendingEditAfterConfirmationCharacterizesStatusOverwrite(t *testing.T) {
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

	loaded := make(chan struct{})
	confirmed := make(chan struct{})
	editResult := make(chan error, 1)
	go func() {
		editResult <- db.Transaction(func(tx *gorm.DB) error {
			var stale Order
			if err := tx.First(&stale, "id = ?", order.ID).Error; err != nil {
				return err
			}
			close(loaded)
			<-confirmed
			stale.CustomerName = "Edited after confirmation"
			return tx.Save(&stale).Error
		})
	}()
	<-loaded
	if err := db.Model(&Order{}).Where("id = ?", order.ID).Update("order_status", OrderStatusConfirmed).Error; err != nil {
		t.Fatal(err)
	}
	close(confirmed)
	if err := <-editResult; err != nil {
		t.Fatal(err)
	}

	var final Order
	if err := db.First(&final, "id = ?", order.ID).Error; err != nil {
		t.Fatal(err)
	}
	// Characterization for Plan 008: full-row Save restores the stale pending
	// status while applying an edit that should have been rejected.
	if final.OrderStatus != OrderStatusPendingConfirmation || final.CustomerName != "Edited after confirmation" {
		t.Fatalf("expected stale edit overwrite, got status=%s name=%q", final.OrderStatus, final.CustomerName)
	}
}
