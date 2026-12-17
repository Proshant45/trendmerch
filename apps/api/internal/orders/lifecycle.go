package orders

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"trendmerch-api/internal/catalog"
	"trendmerch-api/internal/documents"
	commandidempotency "trendmerch-api/internal/idempotency"
	"trendmerch-api/internal/inventory"
)

var (
	ErrIdempotencyKeyRequired = errors.New("idempotency key is required")
	ErrPaymentNotSettled      = errors.New("payment requirements are not satisfied")
	ErrAlreadyDispatched      = errors.New("order has already been dispatched")
	ErrDeliveryAttempt        = errors.New("invalid delivery attempt transition")
	ErrDeliveryFailureReason  = errors.New("delivery failure reason is required")
	ErrCatalogItemUnsellable  = errors.New("order item is no longer sellable")
	ErrReservationCoverage    = errors.New("order reservations do not cover every stock item")
	ErrPreorderApprovalReason = errors.New("preorder approval reason is required")
)

type LifecycleActor struct{ Type, ID string }

type ReadyStockLifecycle interface {
	Confirm(context.Context, string, string, LifecycleActor) (*OrderResponse, error)
	ConfirmPreorder(context.Context, string, string, LifecycleActor) (*OrderResponse, error)
	ApprovePreorder(context.Context, string, string, string, LifecycleActor) (*OrderResponse, error)
	Cancel(context.Context, string, string, string, LifecycleActor) (*OrderResponse, error)
	Dispatch(context.Context, string, string, LifecycleActor) (*OrderResponse, error)
	Deliver(context.Context, string, string, LifecycleActor) (*OrderResponse, error)
	FailDelivery(context.Context, string, string, string, LifecycleActor) (*OrderResponse, error)
	RetryDelivery(context.Context, string, string, LifecycleActor) (*OrderResponse, error)
}

func (o *Order) preorderPaymentVerified() bool {
	return o.PaymentStatus == PaymentStatusAdvancePaid || o.PaymentStatus == PaymentStatusPaid ||
		(o.PaymentStatus == PaymentStatusPartiallyPaid && o.Total-o.AmountDue >= o.AdvanceRequired)
}

func canFinishDelivery(order *Order) bool {
	return (order.OrderType == OrderTypeReadyStock && order.OrderStatus == OrderStatusConfirmed) ||
		(order.OrderType == OrderTypePreorder && order.OrderStatus == OrderStatusShipped)
}

func (s *readyStockLifecycle) Deliver(ctx context.Context, orderID, key string, actor LifecycleActor) (*OrderResponse, error) {
	requestHash := operationRequestHash("deliver", struct{}{})
	return s.run(ctx, orderID, key, "delivered", requestHash, actor, func(tx *gorm.DB, order *Order) error {
		now := time.Now().UTC()
		result := tx.Model(&deliveryRecord{}).Where("order_id = ? AND status = ?", order.ID, "dispatched").Updates(map[string]any{"status": "delivered", "delivered_at": now, "updated_at": now})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected != 1 {
			return ErrInvalidOrderTransition
		}
		order.DeliveryStatus = DeliveryStatusDelivered
		if err := tx.Model(&deliveryAttempt{}).Where("order_id = ? AND status = ?", order.ID, "in_transit").Updates(map[string]any{"status": "succeeded", "succeeded_at": now, "updated_at": now}).Error; err != nil {
			return err
		}
		if err := tx.Save(order).Error; err != nil {
			return err
		}
		if err := completeIfSettled(tx, order); err != nil {
			return err
		}
		return recordLifecycle(tx, order.ID, "dispatched", "delivered", "", key, requestHash, actor, "DeliveryDelivered")
	})
}

func (s *readyStockLifecycle) FailDelivery(ctx context.Context, orderID, key, reason string, actor LifecycleActor) (*OrderResponse, error) {
	if reason == "" {
		return nil, ErrDeliveryFailureReason
	}
	requestHash := operationRequestHash("delivery_failed", struct {
		Reason string `json:"reason"`
	}{Reason: reason})
	return s.run(ctx, orderID, key, DeliveryStatusDeliveryFailed, requestHash, actor, func(tx *gorm.DB, order *Order) error {
		if !canFinishDelivery(order) || order.DeliveryStatus != DeliveryStatusShipped {
			return ErrDeliveryAttempt
		}
		now := time.Now().UTC()
		var delivery deliveryRecord
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("order_id = ?", order.ID).First(&delivery).Error; err != nil {
			return err
		}
		if delivery.Status != "dispatched" {
			return ErrDeliveryAttempt
		}
		result := tx.Model(&deliveryAttempt{}).Where("order_id = ? AND status = ?", order.ID, "in_transit").Updates(map[string]any{
			"status": "failed", "failure_reason": reason, "failed_at": now, "updated_at": now,
		})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected != 1 {
			return ErrDeliveryAttempt
		}
		if err := tx.Model(&delivery).Updates(map[string]any{"status": "failed", "updated_at": now}).Error; err != nil {
			return err
		}
		order.DeliveryStatus = DeliveryStatusDeliveryFailed
		if err := tx.Save(order).Error; err != nil {
			return err
		}
		return recordLifecycle(tx, order.ID, DeliveryStatusShipped, DeliveryStatusDeliveryFailed, reason, key, requestHash, actor, "DeliveryFailed")
	})
}

func (s *readyStockLifecycle) RetryDelivery(ctx context.Context, orderID, key string, actor LifecycleActor) (*OrderResponse, error) {
	requestHash := operationRequestHash("delivery_retry", struct{}{})
	return s.run(ctx, orderID, key, DeliveryStatusShipped, requestHash, actor, func(tx *gorm.DB, order *Order) error {
		if !canFinishDelivery(order) || order.DeliveryStatus != DeliveryStatusDeliveryFailed {
			return ErrDeliveryAttempt
		}
		now := time.Now().UTC()
		var delivery deliveryRecord
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("order_id = ?", order.ID).First(&delivery).Error; err != nil {
			return err
		}
		if delivery.Status != "failed" {
			return ErrDeliveryAttempt
		}
		var last deliveryAttempt
		if err := tx.Where("delivery_id = ?", delivery.ID).Order("attempt_number DESC").First(&last).Error; err != nil {
			return err
		}
		attempt := deliveryAttempt{
			ID: newLifecycleID(), DeliveryID: delivery.ID, OrderID: order.ID,
			AttemptNumber: last.AttemptNumber + 1, Status: "in_transit",
			IdempotencyKey: key + ":attempt", ActorType: actor.Type, AttemptedAt: now,
		}
		if actor.ID != "" {
			attempt.ActorID = &actor.ID
		}
		if err := tx.Create(&attempt).Error; err != nil {
			return err
		}
		if err := tx.Model(&delivery).Updates(map[string]any{"status": "dispatched", "updated_at": now}).Error; err != nil {
			return err
		}
		order.DeliveryStatus = DeliveryStatusShipped
		if err := tx.Save(order).Error; err != nil {
			return err
		}
		return recordLifecycle(tx, order.ID, DeliveryStatusDeliveryFailed, DeliveryStatusShipped, "delivery_retry", key, requestHash, actor, "DeliveryRetried")
	})
}

type readyStockLifecycle struct{ db *gorm.DB }

func NewReadyStockLifecycle(db *gorm.DB) ReadyStockLifecycle { return &readyStockLifecycle{db: db} }

type deliveryRecord struct {
	ID, OrderID, Status  string
	DispatchedAt         *time.Time
	CreatedAt, UpdatedAt time.Time
}

func (deliveryRecord) TableName() string { return "deliveries" }

type deliveryAttempt struct {
	ID             string `gorm:"type:uuid;primaryKey"`
	DeliveryID     string `gorm:"type:uuid;not null"`
	OrderID        string `gorm:"type:uuid;not null"`
	AttemptNumber  int    `gorm:"not null"`
	Status         string `gorm:"not null"`
	FailureReason  *string
	IdempotencyKey string    `gorm:"not null;uniqueIndex"`
	ActorType      string    `gorm:"not null"`
	ActorID        *string   `gorm:"type:uuid"`
	AttemptedAt    time.Time `gorm:"not null"`
	FailedAt       *time.Time
	SucceededAt    *time.Time
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

func (deliveryAttempt) TableName() string { return "delivery_attempts" }

type lifecycleTransition struct {
	ID, AggregateType, AggregateID, ToState, Reason, ActorType string
	FromState, ActorID, IdempotencyKey                         *string
	RequestHash                                                string
	CreatedAt                                                  time.Time
}

func (lifecycleTransition) TableName() string { return "lifecycle_transitions" }

type outboxEvent struct {
	ID, EventType, AggregateType, AggregateID string
	Payload                                   []byte `gorm:"type:jsonb"`
	OccurredAt                                time.Time
}

func (outboxEvent) TableName() string { return "outbox_events" }

func (s *readyStockLifecycle) Confirm(ctx context.Context, orderID, key string, actor LifecycleActor) (*OrderResponse, error) {
	requestHash := operationRequestHash("confirm", struct{}{})
	return s.run(ctx, orderID, key, OrderStatusConfirmed, requestHash, actor, func(tx *gorm.DB, order *Order) error {
		if order.OrderStatus != OrderStatusPendingConfirmation {
			return ErrInvalidOrderTransition
		}
		if order.OrderType != OrderTypeReadyStock {
			return ErrInvalidOrderTransition
		}
		if order.PaymentPlan != PaymentPlanCODOnly && order.PaymentStatus != PaymentStatusPaid {
			return ErrPaymentNotSettled
		}
		stock := inventory.NewSQLStore(tx)
		for _, item := range order.Items {
			if item.VariantID == nil || item.FulfillmentType != "stock" {
				continue
			}
			sellable, err := catalog.NewRepository(tx).VariantIsSellable(ctx, *item.VariantID)
			if err != nil {
				return err
			}
			if !sellable {
				return ErrCatalogItemUnsellable
			}
			_, _, err = stock.Reserve(ctx, inventory.ReserveCommand{OrderItemID: item.ID, VariantID: *item.VariantID, LocationID: inventory.DefaultLocationID, Quantity: item.Quantity, IdempotencyKey: key + ":reserve:" + item.ID, Actor: inventory.Actor{Type: actor.Type, ID: actor.ID}})
			if err != nil {
				return err
			}
		}
		if err := consumeCoupon(tx, order); err != nil {
			return err
		}
		from := order.OrderStatus
		now := time.Now().UTC()
		order.OrderStatus, order.DeliveryStatus, order.ConfirmedAt = OrderStatusConfirmed, DeliveryStatusReadyForShipment, &now
		if order.PaymentPlan == PaymentPlanCODOnly {
			order.PaymentStatus = PaymentStatusCODPending
		}
		if err := tx.Save(order).Error; err != nil {
			return err
		}
		delivery := deliveryRecord{ID: newLifecycleID(), OrderID: order.ID, Status: "ready"}
		if err := tx.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "order_id"}}, DoNothing: true}).Create(&delivery).Error; err != nil {
			return err
		}
		if _, err := documents.NewService(tx).IssueInvoice(ctx, order.ID, key+":invoice", documents.Actor{Type: actor.Type, ID: actor.ID}); err != nil {
			return err
		}
		return recordLifecycle(tx, order.ID, from, OrderStatusConfirmed, "", key, requestHash, actor, "OrderConfirmed")
	})
}

func (s *readyStockLifecycle) ConfirmPreorder(ctx context.Context, orderID, key string, actor LifecycleActor) (*OrderResponse, error) {
	requestHash := operationRequestHash("confirm_preorder", struct{}{})
	return s.run(ctx, orderID, key, OrderStatusConfirmed, requestHash, actor, func(tx *gorm.DB, order *Order) error {
		if order.OrderStatus != OrderStatusPendingConfirmation || order.OrderType != OrderTypePreorder {
			return ErrInvalidOrderTransition
		}
		if !order.preorderPaymentVerified() {
			return ErrPaymentNotSettled
		}
		now := time.Now().UTC()
		from := order.OrderStatus
		order.OrderStatus, order.ConfirmedAt = OrderStatusConfirmed, &now
		if err := tx.Save(order).Error; err != nil {
			return err
		}
		return recordLifecycle(tx, order.ID, from, OrderStatusConfirmed, "payment_verified", key, requestHash, actor, "PreorderConfirmed")
	})
}

func (s *readyStockLifecycle) ApprovePreorder(ctx context.Context, orderID, key, reason string, actor LifecycleActor) (*OrderResponse, error) {
	if len([]rune(strings.TrimSpace(reason))) == 0 {
		return nil, ErrPreorderApprovalReason
	}
	reason = strings.TrimSpace(reason)
	requestHash := operationRequestHash("approve_preorder", struct {
		Reason string `json:"reason"`
	}{Reason: reason})
	return s.run(ctx, orderID, key, OrderStatusConfirmed, requestHash, actor, func(tx *gorm.DB, order *Order) error {
		if order.OrderStatus != OrderStatusPendingConfirmation || order.OrderType != OrderTypePreorder {
			return ErrInvalidOrderTransition
		}
		now := time.Now().UTC()
		from := order.OrderStatus
		order.OrderStatus, order.ConfirmedAt = OrderStatusConfirmed, &now
		if err := tx.Save(order).Error; err != nil {
			return err
		}
		return recordLifecycle(tx, order.ID, from, OrderStatusConfirmed, reason, key, requestHash, actor, "PreorderApproved")
	})
}

func (s *readyStockLifecycle) Cancel(ctx context.Context, orderID, reason, key string, actor LifecycleActor) (*OrderResponse, error) {
	requestHash := operationRequestHash("cancel", struct {
		Reason string `json:"reason"`
	}{Reason: reason})
	return s.run(ctx, orderID, key, OrderStatusCancelled, requestHash, actor, func(tx *gorm.DB, order *Order) error {
		if actor.Type == "customer" && (order.CustomerID == nil || *order.CustomerID != actor.ID || order.OrderStatus != OrderStatusPendingConfirmation || (order.PaymentStatus != PaymentStatusUnpaid && order.PaymentStatus != PaymentStatusPendingVerification && order.PaymentStatus != PaymentStatusRejected)) {
			return ErrInvalidOrderTransition
		}
		if order.OrderStatus != OrderStatusPendingConfirmation && order.OrderStatus != OrderStatusConfirmed {
			return ErrInvalidOrderTransition
		}
		if order.OrderType == OrderTypePreorder {
			var dropID string
			if err := tx.Raw(`SELECT drop_id FROM order_items WHERE order_id=? AND drop_id IS NOT NULL LIMIT 1`, order.ID).Scan(&dropID).Error; err != nil {
				return err
			}
			var dropStatus string
			if err := tx.Table("drops").Select("status").Where("id=?", dropID).Scan(&dropStatus).Error; err != nil {
				return err
			}
			if actor.Type == "customer" && dropStatus != "live" {
				return ErrInvalidOrderTransition
			}
			if order.PaymentStatus == PaymentStatusPendingVerification {
				request := struct {
					ID, OrderID, Status, Reason, ActorType string
					ActorID                                *string
					CreatedAt                              time.Time
				}{ID: newLifecycleID(), OrderID: order.ID, Status: "pending", Reason: strings.TrimSpace(reason), ActorType: actor.Type, ActorID: &actor.ID, CreatedAt: time.Now().UTC()}
				result := tx.Table("preorder_cancellation_requests").Clauses(clause.OnConflict{DoNothing: true}).Create(&request)
				if result.Error != nil {
					return result.Error
				}
				order.CancellationPending = true
				if result.RowsAffected == 0 {
					// Keep this key replayable without publishing a second request.
					return recordTransition(tx, order.ID, order.OrderStatus, order.OrderStatus, reason, key, requestHash, actor)
				}
				return recordLifecycle(tx, order.ID, order.OrderStatus, order.OrderStatus, reason, key, requestHash, actor, "PreorderCancellationRequested")
			}
			request := map[string]any{"id": newLifecycleID(), "order_id": order.ID, "status": "pending", "reason": strings.TrimSpace(reason), "actor_type": actor.Type, "created_at": time.Now().UTC()}
			if actor.ID != "" {
				request["actor_id"] = actor.ID
			}
			if err := tx.Table("preorder_cancellation_requests").Create(request).Error; err != nil {
				return err
			}
			paidAmount := order.Total - order.AmountDue
			if paidAmount < 0 {
				paidAmount = 0
			}
			from := order.OrderStatus
			if err := resolvePendingPreorderCancellation(ctx, tx, order, paidAmount, key, actor); err != nil {
				return err
			}
			return recordLifecycle(tx, order.ID, from, OrderStatusCancelled, reason, key, requestHash, actor, "PreorderCancelled")
		}
		var delivery deliveryRecord
		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("order_id = ?", order.ID).First(&delivery).Error
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		if (err == nil && delivery.Status != "ready") || (order.DeliveryStatus != DeliveryStatusNotReady && order.DeliveryStatus != DeliveryStatusReadyForShipment) {
			return ErrAlreadyDispatched
		}
		if order.OrderStatus == OrderStatusConfirmed {
			var reservations []inventory.Reservation
			if err := tx.Where("order_item_id IN (SELECT id FROM order_items WHERE order_id = ?) AND state = ?", order.ID, inventory.ReservationActive).Find(&reservations).Error; err != nil {
				return err
			}
			stock := inventory.NewSQLStore(tx)
			for _, reservation := range reservations {
				if _, _, err := stock.Release(ctx, inventory.ReservationCommand{ReservationID: reservation.ID, IdempotencyKey: key + ":release:" + reservation.ID, Actor: inventory.Actor{Type: actor.Type, ID: actor.ID}}); err != nil {
					return err
				}
			}
		}
		from := order.OrderStatus
		now := time.Now().UTC()
		order.OrderStatus, order.CancelledAt = OrderStatusCancelled, &now
		if err := tx.Save(order).Error; err != nil {
			return err
		}
		if err := documents.NewService(tx).HandleCancellation(ctx, order.ID, reason, key, documents.Actor{Type: actor.Type, ID: actor.ID}); err != nil {
			return err
		}
		return recordLifecycle(tx, order.ID, from, OrderStatusCancelled, reason, key, requestHash, actor, "OrderCancelled")
	})
}

func (s *readyStockLifecycle) Dispatch(ctx context.Context, orderID, key string, actor LifecycleActor) (*OrderResponse, error) {
	requestHash := operationRequestHash("dispatch", struct{}{})
	return s.run(ctx, orderID, key, "dispatched", requestHash, actor, func(tx *gorm.DB, order *Order) error {
		preorderDispatch := order.OrderType == OrderTypePreorder && order.OrderStatus == OrderStatusReadyToShip
		if !preorderDispatch && (order.OrderType != OrderTypeReadyStock || order.OrderStatus != OrderStatusConfirmed) {
			return ErrInvalidOrderTransition
		}
		if preorderDispatch {
			switch order.PaymentPlan {
			case PaymentPlanAdvanceThenCOD:
				if !order.preorderPaymentVerified() {
					return ErrPaymentNotSettled
				}
				if order.AmountDue > 0 {
					order.PaymentStatus = PaymentStatusCODPending
				}
			default:
				if order.AmountDue != 0 || order.PaymentStatus != PaymentStatusPaid {
					return ErrPaymentNotSettled
				}
			}
		}
		var reservations []inventory.Reservation
		if err := tx.Where("order_item_id IN (SELECT id FROM order_items WHERE order_id = ?) AND state = ?", order.ID, inventory.ReservationActive).Find(&reservations).Error; err != nil {
			return err
		}
		reservationsByItem := make(map[string]inventory.Reservation, len(reservations))
		for _, reservation := range reservations {
			reservationsByItem[reservation.OrderItemID] = reservation
		}
		for _, item := range order.Items {
			if item.FulfillmentType != "stock" || item.VariantID == nil {
				continue
			}
			reservation, ok := reservationsByItem[item.ID]
			if !ok || reservation.VariantID != *item.VariantID || reservation.Quantity != item.Quantity {
				return ErrReservationCoverage
			}
		}
		stock := inventory.NewSQLStore(tx)
		for _, reservation := range reservations {
			if _, _, err := stock.Consume(ctx, inventory.ReservationCommand{ReservationID: reservation.ID, IdempotencyKey: key + ":consume:" + reservation.ID, Actor: inventory.Actor{Type: actor.Type, ID: actor.ID}}); err != nil {
				return err
			}
		}
		now := time.Now().UTC()
		result := tx.Model(&deliveryRecord{}).Where("order_id = ? AND status = ?", order.ID, "ready").Updates(map[string]any{"status": "dispatched", "dispatched_at": now, "updated_at": now})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected != 1 {
			return ErrInvalidOrderTransition
		}
		var delivery deliveryRecord
		if err := tx.Where("order_id = ?", order.ID).First(&delivery).Error; err != nil {
			return err
		}
		attempt := deliveryAttempt{
			ID: newLifecycleID(), DeliveryID: delivery.ID, OrderID: order.ID,
			AttemptNumber: 1, Status: "in_transit", IdempotencyKey: key + ":attempt",
			ActorType: actor.Type, AttemptedAt: now,
		}
		if actor.ID != "" {
			attempt.ActorID = &actor.ID
		}
		if err := tx.Create(&attempt).Error; err != nil {
			return err
		}
		order.DeliveryStatus = DeliveryStatusShipped
		if preorderDispatch {
			order.OrderStatus = OrderStatusShipped
		}
		if err := tx.Save(order).Error; err != nil {
			return err
		}
		return recordLifecycle(tx, order.ID, "ready", "dispatched", "", key, requestHash, actor, "DeliveryDispatched")
	})
}

func (s *readyStockLifecycle) run(ctx context.Context, orderID, key, expectedState, requestHash string, actor LifecycleActor, command func(*gorm.DB, *Order) error) (*OrderResponse, error) {
	if key == "" {
		return nil, ErrIdempotencyKeyRequired
	}
	var response OrderResponse
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := commandidempotency.Lock(ctx, tx, commandidempotency.ScopeOrderLifecycle, key); err != nil {
			return err
		}
		var prior lifecycleTransition
		if err := tx.Where("idempotency_key = ?", key).First(&prior).Error; err == nil {
			// A deferred preorder cancellation records the unchanged order state.
			pendingCancellation := expectedState == OrderStatusCancelled && prior.FromState != nil && *prior.FromState == prior.ToState
			if prior.AggregateID != orderID || (prior.ToState != expectedState && !pendingCancellation) || prior.RequestHash != requestHash {
				return inventory.ErrIdempotencyConflict
			}
			order, err := NewRepository(tx).FindOrderByID(ctx, orderID)
			if err != nil {
				return err
			}
			response = ToOrderResponse(order)
			return nil
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		var order Order
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Preload("Items").First(&order, "id = ?", orderID).Error; err != nil {
			return err
		}
		if err := command(tx, &order); err != nil {
			return err
		}
		response = ToOrderResponse(&order)
		return nil
	})
	return &response, err
}

func recordLifecycle(tx *gorm.DB, orderID, from, to, reason, key, requestHash string, actor LifecycleActor, eventType string) error {
	if err := recordTransition(tx, orderID, from, to, reason, key, requestHash, actor); err != nil {
		return err
	}
	payload, _ := json.Marshal(map[string]string{"order_id": orderID, "from": from, "to": to})
	return tx.Create(&outboxEvent{ID: newLifecycleID(), EventType: eventType, AggregateType: "order", AggregateID: orderID, Payload: payload}).Error
}

func recordTransition(tx *gorm.DB, orderID, from, to, reason, key, requestHash string, actor LifecycleActor) error {
	fromCopy, keyCopy := from, key
	transition := lifecycleTransition{ID: newLifecycleID(), AggregateType: "order", AggregateID: orderID, FromState: &fromCopy, ToState: to, Reason: reason, ActorType: actor.Type, IdempotencyKey: &keyCopy, RequestHash: requestHash}
	if actor.ID != "" {
		actorID := actor.ID
		transition.ActorID = &actorID
	}
	return tx.Create(&transition).Error
}

func newLifecycleID() string {
	id, err := uuid.NewV7()
	if err != nil {
		panic(err)
	}
	return id.String()
}
