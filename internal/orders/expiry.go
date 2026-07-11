package orders

import (
	"context"
	"log/slog"
	"time"

	"gorm.io/gorm"
)

func ExpirePendingReadyStock(ctx context.Context, db *gorm.DB, olderThan time.Time) (int, error) {
	var ids []string
	if err := db.WithContext(ctx).Model(&Order{}).Where("order_type = ? AND order_status = ? AND created_at < ?", OrderTypeReadyStock, OrderStatusPendingConfirmation, olderThan).Pluck("id", &ids).Error; err != nil {
		return 0, err
	}
	expired := 0
	for _, id := range ids {
		err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			now := time.Now().UTC()
			result := tx.Model(&Order{}).Where("id = ? AND order_status = ?", id, OrderStatusPendingConfirmation).Updates(map[string]any{"order_status": OrderStatusCancelled, "cancelled_at": now, "updated_at": now})
			if result.Error != nil {
				return result.Error
			}
			if result.RowsAffected == 0 {
				return nil
			}
			actor := LifecycleActor{Type: "system"}
			requestHash := operationRequestHash("expiry", struct{}{})
			if err := recordLifecycle(tx, id, OrderStatusPendingConfirmation, OrderStatusCancelled, "confirmation_expired", "expiry:"+id, requestHash, actor, "OrderExpired"); err != nil {
				return err
			}
			expired++
			return nil
		})
		if err != nil {
			return expired, err
		}
	}
	return expired, nil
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
