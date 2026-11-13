package notices

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type OutboxEvent struct {
	ID, EventType, AggregateType, AggregateID string
	Payload                                   []byte
}

type Repository interface {
	ListPendingEvents(context.Context, []string, int) ([]OutboxEvent, error)
	ExpandEvent(context.Context, OutboxEvent, time.Time) error
	ListDueNoticeIDs(context.Context, int, time.Time) ([]string, error)
	ClaimNotice(context.Context, string) (*Notice, error)
	SaveNotice(context.Context, *Notice) error
}

type SQLRepository struct{ db *gorm.DB }

func NewRepository(db *gorm.DB) Repository { return &SQLRepository{db: db} }

func (r *SQLRepository) ListPendingEvents(ctx context.Context, eventTypes []string, limit int) ([]OutboxEvent, error) {
	var events []OutboxEvent
	err := r.db.WithContext(ctx).Table("outbox_events").Where("processed_at IS NULL AND event_type IN ?", eventTypes).Order("occurred_at,id").Limit(limit).Find(&events).Error
	return events, err
}

func (r *SQLRepository) ExpandEvent(ctx context.Context, event OutboxEvent, now time.Time) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var recipients []struct{ CustomerID, OrderID, DropID, Phone, Email string }
		switch event.AggregateType {
		case "order":
			if err := tx.Raw(`SELECT o.customer_id,o.id order_id,COALESCE(oi.drop_id::text,'') drop_id,o.customer_phone_normalized phone,o.customer_email email FROM orders o LEFT JOIN order_items oi ON oi.order_id=o.id WHERE o.id=? LIMIT 1`, event.AggregateID).Scan(&recipients).Error; err != nil {
				return err
			}
		case "drop":
			if err := tx.Raw(`SELECT DISTINCT o.customer_id,o.id order_id,?::text drop_id,o.customer_phone_normalized phone,o.customer_email email FROM orders o JOIN order_items oi ON oi.order_id=o.id WHERE oi.drop_id=?`, event.AggregateID, event.AggregateID).Scan(&recipients).Error; err != nil {
				return err
			}
		case "payment_attempt":
			if err := tx.Raw(`SELECT o.customer_id,o.id order_id,COALESCE(oi.drop_id::text,'') drop_id,o.customer_phone_normalized phone,o.customer_email email FROM payment_attempts pa JOIN orders o ON o.id=pa.order_id LEFT JOIN order_items oi ON oi.order_id=o.id WHERE pa.id=? LIMIT 1`, event.AggregateID).Scan(&recipients).Error; err != nil {
				return err
			}
		}
		for _, recipient := range recipients {
			for _, destination := range []struct{ channel, value string }{{"sms", recipient.Phone}, {"email", recipient.Email}} {
				if destination.value == "" {
					continue
				}
				notice := Notice{ID: uuid.NewString(), OutboxEventID: event.ID, CustomerID: optional(recipient.CustomerID), OrderID: optional(recipient.OrderID), DropID: optional(recipient.DropID), EventType: event.EventType, Channel: destination.channel, Destination: destination.value, Payload: event.Payload, Status: "pending", NextAttemptAt: now}
				if err := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&notice).Error; err != nil {
					return err
				}
			}
		}
		return tx.Table("outbox_events").Where("id=? AND processed_at IS NULL", event.ID).Update("processed_at", now).Error
	})
}

func (r *SQLRepository) ListDueNoticeIDs(ctx context.Context, limit int, now time.Time) ([]string, error) {
	var ids []string
	err := r.db.WithContext(ctx).Model(&Notice{}).Where("status IN ('pending','failed') AND next_attempt_at<=?", now).Order("next_attempt_at,id").Limit(limit).Pluck("id", &ids).Error
	return ids, err
}

func (r *SQLRepository) ClaimNotice(ctx context.Context, id string) (*Notice, error) {
	var result *Notice
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var notice Notice
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&notice, "id=?", id).Error; err != nil {
			return err
		}
		if notice.Status != "pending" && notice.Status != "failed" {
			return nil
		}
		notice.Status = "processing"
		if err := tx.Save(&notice).Error; err != nil {
			return err
		}
		result = &notice
		return nil
	})
	return result, err
}

func (r *SQLRepository) SaveNotice(ctx context.Context, notice *Notice) error {
	if notice == nil {
		return errors.New("notice is required")
	}
	return r.db.WithContext(ctx).Save(notice).Error
}

func optional(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}
