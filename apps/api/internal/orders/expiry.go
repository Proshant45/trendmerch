package orders

import (
	"context"
	"log/slog"
	"time"

	"gorm.io/gorm"
)

func ExpirePendingReadyStock(ctx context.Context, db *gorm.DB, olderThan time.Time) (int, error) {
	var ids []string
	repo := SQLRepository{db: db}
	if err := repo.expirableOrders(ctx, olderThan).Pluck("id", &ids).Error; err != nil {
		return 0, err
	}
	expired := 0
	for _, id := range ids {
		changed, err := expireCandidate(ctx, db, id, olderThan)
		if changed {
			expired++
		}
		if err != nil {
			return expired, err
		}
	}
	return expired, nil
}

// Recheck eligibility in the update, since staff may have verified a
// transfer after the worker selected the candidate.
func expireCandidate(ctx context.Context, db *gorm.DB, id string, olderThan time.Time) (bool, error) {
	changed := false
	err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		repo := SQLRepository{db: tx}
		var err error
		changed, err = repo.expireOrder(ctx, id, olderThan)
		if err != nil || !changed {
			return err
		}
		return recordLifecycle(tx, id, OrderStatusPendingConfirmation, OrderStatusCancelled, "confirmation_expired", "expiry:"+id, operationRequestHash("expiry", struct{}{}), LifecycleActor{Type: "system"}, "OrderExpired")
	})
	return changed && err == nil, err
}

func StartReadyStockExpiryWorker(db *gorm.DB, window, interval time.Duration) context.CancelFunc {
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case now := <-ticker.C:
				if _, err := ExpirePendingReadyStock(ctx, db, now.Add(-window)); err != nil {
					slog.Error("ready-stock expiry failed", "error", err)
				}
			}
		}
	}()
	return cancel
}
