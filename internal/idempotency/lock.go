package idempotency

import (
	"context"

	"gorm.io/gorm"
)

const (
	ScopeCheckout       = "checkout"
	ScopeOrderLifecycle = "order-lifecycle"
	ScopeDropLifecycle  = "drop-lifecycle"
	ScopeOrderPayment   = "order-payment"
	ScopePaymentAttempt = "payment-attempt"
	ScopeReturn         = "return"
	ScopeInventory      = "inventory"
)

// Lock serializes commands sharing an idempotency scope and key for the life
// of the current transaction. PostgreSQL releases the lock on commit/rollback,
// so failed commands never leave a permanent in-progress claim.
func Lock(ctx context.Context, tx *gorm.DB, scope, key string) error {
	if tx.Dialector.Name() != "postgres" {
		return nil
	}
	return tx.WithContext(ctx).Exec(
		"SELECT pg_advisory_xact_lock(hashtextextended(?, 0))",
		scope+":"+key,
	).Error
}
