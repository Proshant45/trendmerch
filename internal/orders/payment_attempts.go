package orders

import (
	"context"
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"trendmerch-api/internal/documents"
	commandidempotency "trendmerch-api/internal/idempotency"
	"trendmerch-api/internal/inventory"
)

var (
	ErrPaymentAttemptNotFound         = errors.New("payment attempt not found")
	ErrPaymentAttemptTransition       = errors.New("invalid payment attempt transition")
	ErrPaymentRejectionReasonRequired = errors.New("payment rejection reason is required")
	ErrPaymentRejectionReasonInvalid  = errors.New("payment rejection reason is not a recognised code")
	ErrPaymentRejectionNoteTooLong    = errors.New("payment rejection note exceeds maximum length")
)

// PaymentAttemptActionRequest is the admin payload for verify/reject. For
// reject, Reason must be one of the PaymentRejectionReason* constants and
// Note is optional free text capped at PaymentRejectionNoteMaxLength.
type PaymentAttemptActionRequest struct {
	Reason string `json:"reason"`
	Note   string `json:"note,omitempty"`
}

type ReadyStockPaymentAttempts interface {
	Submit(context.Context, string, string, string, ManualPaymentAttemptRequest) (*PaymentAttemptResponse, error)
	Verify(context.Context, string, string, LifecycleActor) (*PaymentAttemptResponse, error)
	Reject(context.Context, string, string, string, string, LifecycleActor) (*PaymentAttemptResponse, error)
	ListPending(context.Context, int) ([]PaymentAttemptResponse, error)
	ListForOrder(context.Context, string, string) ([]PaymentAttemptResponse, error)
}

type readyStockPaymentAttempts struct {
	db         *gorm.DB
	dropReader DropReader
}

func NewReadyStockPaymentAttemptsWithDropReader(db *gorm.DB, reader DropReader) ReadyStockPaymentAttempts {
	return &readyStockPaymentAttempts{db: db, dropReader: reader}
}

type paymentAttemptCommand struct {
	ID               string    `gorm:"type:uuid;primaryKey"`
	PaymentAttemptID string    `gorm:"type:uuid;not null"`
	IdempotencyKey   string    `gorm:"not null;uniqueIndex"`
	Operation        string    `gorm:"not null"`
	RequestHash      string    `gorm:"not null"`
	CreatedAt        time.Time `gorm:"not null"`
}

func (paymentAttemptCommand) TableName() string { return "payment_attempt_commands" }

func NewReadyStockPaymentAttempts(db *gorm.DB) ReadyStockPaymentAttempts {
	return &readyStockPaymentAttempts{db: db}
}

func (s *readyStockPaymentAttempts) Submit(ctx context.Context, customerID, orderID, key string, cmd ManualPaymentAttemptRequest) (*PaymentAttemptResponse, error) {
	if key == "" {
		return nil, ErrIdempotencyKeyRequired
	}
	method := strings.ToLower(strings.TrimSpace(cmd.Method))
	if method != PaymentMethodManualBKash && method != PaymentMethodManualNagad {
		return nil, ErrInvalidPaymentMethod
	}
	if cmd.Amount <= 0 || strings.TrimSpace(cmd.ExternalReference) == "" || strings.TrimSpace(cmd.SenderPhone) == "" {
		return nil, ErrInvalidPaymentAmount
	}
	hash := operationRequestHash("payment_attempt_submit", cmd)
	var result PaymentAttempt
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := commandidempotency.Lock(ctx, tx, commandidempotency.ScopePaymentAttempt, key); err != nil {
			return err
		}
		if err := tx.Where("idempotency_key = ?", key).First(&result).Error; err == nil {
			if result.OrderID != orderID || result.CustomerID != customerID || result.RequestHash != hash {
				return inventory.ErrIdempotencyConflict
			}
			return nil
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		enabled, err := NewRepository(tx).(ManualPaymentMethodReader).IsManualPaymentMethodEnabled(ctx, method)
		if err != nil {
			return err
		}
		if !enabled {
			return ErrPaymentMethodUnavailable
		}
		var order Order
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&order, "id = ? AND customer_id = ?", orderID, customerID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrOrderNotFound
			}
			return err
		}
		if (order.OrderType != OrderTypeReadyStock && order.OrderType != OrderTypePreorder) || order.OrderStatus != OrderStatusPendingConfirmation {
			return ErrPaymentAttemptTransition
		}
		var activeCount int64
		if err := tx.Model(&PaymentAttempt{}).Where("order_id = ? AND status IN ?", order.ID, []string{PaymentAttemptSubmitted, PaymentAttemptAmountMismatch}).Count(&activeCount).Error; err != nil {
			return err
		}
		if activeCount > 0 {
			return ErrPaymentAttemptTransition
		}
		var replacementID *string
		if strings.TrimSpace(cmd.ReplacesAttemptID) != "" {
			var original PaymentAttempt
			if err := tx.Where("id=? AND order_id=? AND status=? AND correction_deadline>=?", cmd.ReplacesAttemptID, order.ID, PaymentAttemptRejected, time.Now().UTC()).First(&original).Error; err != nil {
				return ErrPaymentAttemptTransition
			}
			replacementID = &original.ID
		} else {
			var openCorrections int64
			if err := tx.Model(&PaymentAttempt{}).Where("order_id=? AND status=? AND correction_deadline>=?", order.ID, PaymentAttemptRejected, time.Now().UTC()).Count(&openCorrections).Error; err != nil {
				return err
			}
			if openCorrections > 0 {
				return ErrPaymentAttemptTransition
			}
		}
		status := PaymentAttemptSubmitted
		if cmd.Amount != expectedPaymentAttemptAmount(&order) {
			status = PaymentAttemptAmountMismatch
		}
		result = PaymentAttempt{ID: newLifecycleID(), OrderID: order.ID, CustomerID: customerID, Method: method, Amount: cmd.Amount, Currency: "BDT", SenderPhone: strings.TrimSpace(cmd.SenderPhone), ExternalReference: strings.TrimSpace(cmd.ExternalReference), Status: status, IdempotencyKey: key, RequestHash: hash, ActorType: "customer", ReplacesAttemptID: replacementID}
		if err := tx.Create(&result).Error; err != nil {
			return err
		}
		if order.PaymentStatus != PaymentStatusPaid {
			order.PaymentStatus = PaymentStatusPendingVerification
			if err := tx.Save(&order).Error; err != nil {
				return err
			}
		}
		return tx.Create(&outboxEvent{ID: newLifecycleID(), EventType: "PaymentAttemptSubmitted", AggregateType: "payment_attempt", AggregateID: result.ID, Payload: []byte(`{"order_id":"` + order.ID + `"}`)}).Error
	})
	if err != nil {
		return nil, err
	}
	response := toPaymentAttemptResponse(&result)
	return &response, nil
}

func (s *readyStockPaymentAttempts) Verify(ctx context.Context, attemptID, key string, actor LifecycleActor) (*PaymentAttemptResponse, error) {
	if key == "" {
		return nil, ErrIdempotencyKeyRequired
	}
	hash := operationRequestHash("payment_attempt_verify", attemptID)
	var result PaymentAttempt
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := commandidempotency.Lock(ctx, tx, commandidempotency.ScopePaymentAttempt, key); err != nil {
			return err
		}
		var command paymentAttemptCommand
		if err := tx.Where("idempotency_key = ?", key).First(&command).Error; err == nil {
			if command.PaymentAttemptID != attemptID || command.Operation != "verify" || command.RequestHash != hash {
				return inventory.ErrIdempotencyConflict
			}
			return tx.First(&result, "id = ?", attemptID).Error
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		var attempt PaymentAttempt
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&attempt, "id = ?", attemptID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrPaymentAttemptNotFound
			}
			return err
		}
		if attempt.Status != PaymentAttemptSubmitted {
			return ErrPaymentAttemptTransition
		}
		var order Order
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&order, "id = ?", attempt.OrderID).Error; err != nil {
			return err
		}
		if order.OrderStatus != OrderStatusPendingConfirmation || order.PaymentStatus == PaymentStatusPaid {
			return ErrPaymentAttemptTransition
		}
		if attempt.Amount != expectedPaymentAttemptAmount(&order) {
			return ErrPaymentAmountMismatch
		}
		var existing PaymentRecord
		ledgerKey := key + ":ledger"
		if err := tx.Where("idempotency_key = ?", ledgerKey).First(&existing).Error; err == nil {
			result = attempt
			return nil
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		payment := PaymentRecord{ID: newLifecycleID(), OrderID: order.ID, Kind: "payment", Amount: attempt.Amount, Currency: "BDT", Method: attempt.Method, Status: "verified", ExternalReference: attempt.ExternalReference, ActorType: actor.Type, IdempotencyKey: ledgerKey, RequestHash: hash}
		if actor.ID != "" {
			payment.ActorID = &actor.ID
		}
		if err := tx.Create(&payment).Error; err != nil {
			return err
		}
		attempt.Status = PaymentAttemptVerified
		attempt.VerifiedPaymentID = &payment.ID
		attempt.ActorType = actor.Type
		if actor.ID != "" {
			attempt.ActorID = &actor.ID
		}
		if err := tx.Save(&attempt).Error; err != nil {
			return err
		}
		if err := tx.Create(&paymentAttemptCommand{ID: newLifecycleID(), PaymentAttemptID: attempt.ID, IdempotencyKey: key, Operation: "verify", RequestHash: hash}).Error; err != nil {
			return err
		}
		if err := recalculatePaymentSummary(tx, &order, actor, key, "PaymentAttemptVerified"); err != nil {
			return err
		}
		purpose := "full payment"
		if order.OrderType == OrderTypePreorder && order.AdvanceRequired > 0 && attempt.Amount == order.AdvanceRequired {
			purpose = "preorder advance"
		}
		if _, err := documents.NewService(tx).IssueReceipt(ctx, order.ID, payment.ID, purpose, key+":receipt", documents.Actor{Type: actor.Type, ID: actor.ID}); err != nil {
			return err
		}
		if err := resolvePendingPreorderCancellation(ctx, tx, &order, attempt.Amount, key, actor); err != nil {
			return err
		}
		result = attempt
		return nil
	})
	if err != nil {
		return nil, err
	}
	response := toPaymentAttemptResponse(&result)
	return &response, nil
}

func expectedPaymentAttemptAmount(order *Order) int {
	if order.OrderType == OrderTypePreorder && order.AdvanceRequired > 0 {
		return order.AdvanceRequired
	}
	return order.Total
}

func (s *readyStockPaymentAttempts) Reject(ctx context.Context, attemptID, key, reason, note string, actor LifecycleActor) (*PaymentAttemptResponse, error) {
	if key == "" {
		return nil, ErrIdempotencyKeyRequired
	}
	reason = strings.TrimSpace(reason)
	note = strings.TrimSpace(note)
	if reason == "" {
		return nil, ErrPaymentRejectionReasonRequired
	}
	if !ValidPaymentRejectionReason(reason) {
		return nil, ErrPaymentRejectionReasonInvalid
	}
	if len(note) > PaymentRejectionNoteMaxLength {
		return nil, ErrPaymentRejectionNoteTooLong
	}
	hash := operationRequestHash("payment_attempt_reject", struct {
		AttemptID string `json:"attempt_id"`
		Reason    string `json:"reason"`
		Note      string `json:"note"`
	}{AttemptID: attemptID, Reason: reason, Note: note})
	var result PaymentAttempt
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := commandidempotency.Lock(ctx, tx, commandidempotency.ScopePaymentAttempt, key); err != nil {
			return err
		}
		var command paymentAttemptCommand
		if err := tx.Where("idempotency_key = ?", key).First(&command).Error; err == nil {
			if command.PaymentAttemptID != attemptID || command.Operation != "reject" || command.RequestHash != hash {
				return inventory.ErrIdempotencyConflict
			}
			return tx.First(&result, "id = ?", attemptID).Error
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&result, "id = ?", attemptID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrPaymentAttemptNotFound
			}
			return err
		}
		if result.Status != PaymentAttemptSubmitted && result.Status != PaymentAttemptAmountMismatch {
			return ErrPaymentAttemptTransition
		}
		result.Status = PaymentAttemptRejected
		result.RejectionReason = optionalPaymentAttemptText(reason)
		result.RejectionNote = optionalPaymentAttemptText(note)
		result.ActorType = actor.Type
		if actor.ID != "" {
			result.ActorID = &actor.ID
		}
		var dropID string
		if err := tx.Table("order_items").Select("drop_id").Where("order_id=? AND drop_id IS NOT NULL", result.OrderID).Limit(1).Scan(&dropID).Error; err != nil {
			return err
		}
		if dropID != "" && s.dropReader != nil {
			drop, err := s.dropReader.GetDrop(ctx, dropID)
			if err != nil {
				return err
			}
			if drop.ClosesAt != nil && !result.CreatedAt.After(*drop.ClosesAt) {
				deadline := time.Now().UTC().Add(time.Duration(drop.CorrectionWindowMinutes) * time.Minute)
				result.CorrectionDeadline = &deadline
				payload := []byte(`{"order_id":"` + result.OrderID + `","correction_deadline":"` + deadline.Format(time.RFC3339) + `"}`)
				if err := tx.Create(&outboxEvent{ID: newLifecycleID(), EventType: "PaymentCorrectionDeadlineSet", AggregateType: "order", AggregateID: result.OrderID, Payload: payload}).Error; err != nil {
					return err
				}
			}
		}
		if err := tx.Save(&result).Error; err != nil {
			return err
		}
		if err := tx.Create(&paymentAttemptCommand{ID: newLifecycleID(), PaymentAttemptID: result.ID, IdempotencyKey: key, Operation: "reject", RequestHash: hash}).Error; err != nil {
			return err
		}
		if err := tx.Model(&Order{}).Where("id = ? AND payment_status = ?", result.OrderID, PaymentStatusPendingVerification).Update("payment_status", PaymentStatusRejected).Error; err != nil {
			return err
		}
		var order Order
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&order, "id=?", result.OrderID).Error; err != nil {
			return err
		}
		if err := resolvePendingPreorderCancellation(ctx, tx, &order, 0, key, actor); err != nil {
			return err
		}
		return tx.Create(&outboxEvent{ID: newLifecycleID(), EventType: "PaymentAttemptRejected", AggregateType: "payment_attempt", AggregateID: result.ID, Payload: []byte(`{"order_id":"` + result.OrderID + `"}`)}).Error
	})
	if err != nil {
		return nil, err
	}
	response := toPaymentAttemptResponse(&result)
	return &response, nil
}

// resolvePendingPreorderCancellation closes the payment-verification race in
// the same transaction as the verification decision. A customer request wins
// regardless of whether the submitted payment is accepted; accepted money is
// represented as a refund obligation instead of being silently discarded.
func resolvePendingPreorderCancellation(ctx context.Context, tx *gorm.DB, order *Order, verifiedAmount int, key string, actor LifecycleActor) error {
	var request struct {
		ID, Reason string
	}
	err := tx.Table("preorder_cancellation_requests").Select("id,reason").Where("order_id=? AND status='pending'", order.ID).Clauses(clause.Locking{Strength: "UPDATE"}).First(&request).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	if err := tx.Table("preorder_cancellation_requests").Where("id=?", request.ID).Updates(map[string]any{"status": "approved", "resolved_at": now}).Error; err != nil {
		return err
	}
	var items []OrderItem
	if err := tx.Where("order_id=?", order.ID).Find(&items).Error; err != nil {
		return err
	}
	for _, item := range items {
		remaining := item.Quantity - item.CancelledQuantity
		if remaining <= 0 {
			continue
		}
		cancellation := map[string]any{"id": newLifecycleID(), "order_item_id": item.ID, "quantity": remaining, "reason": request.Reason, "actor_type": "system", "idempotency_key": key + ":cancel:" + item.ID, "created_at": now}
		if err := tx.Table("preorder_line_cancellations").Create(cancellation).Error; err != nil {
			return err
		}
		if err := tx.Table("order_items").Where("id=?", item.ID).Update("cancelled_quantity", item.Quantity).Error; err != nil {
			return err
		}
	}
	if verifiedAmount > 0 {
		obligation := map[string]any{"id": newLifecycleID(), "order_id": order.ID, "source_type": "preorder_cancellation_request", "source_id": request.ID, "amount": verifiedAmount, "status": "due", "reason": request.Reason, "created_at": now, "updated_at": now}
		if err := tx.Table("refund_obligations").Create(obligation).Error; err != nil {
			return err
		}
		if err := tx.Create(&outboxEvent{ID: newLifecycleID(), EventType: "RefundObligationCreated", AggregateType: "order", AggregateID: order.ID, Payload: []byte(`{"order_id":"` + order.ID + `"}`)}).Error; err != nil {
			return err
		}
		order.PaymentStatus = PaymentStatusPartiallyRefunded
	} else {
		order.PaymentStatus = PaymentStatusRejected
	}
	order.OrderStatus = OrderStatusCancelled
	order.AmountDue = 0
	order.DeliveryCharge = 0
	order.Total = 0
	order.CancelledAt = &now
	if err := tx.Save(order).Error; err != nil {
		return err
	}
	if err := tx.Where("order_id=?", order.ID).Delete(&CouponRedemption{}).Error; err != nil {
		return err
	}
	if err := documents.NewService(tx).HandleCancellation(ctx, order.ID, request.Reason, key+":cancellation-documents", documents.Actor{Type: actor.Type, ID: actor.ID}); err != nil {
		return err
	}
	return tx.Create(&outboxEvent{ID: newLifecycleID(), EventType: "PreorderCancellationApproved", AggregateType: "order", AggregateID: order.ID, Payload: []byte(`{"order_id":"` + order.ID + `"}`)}).Error
}

func (s *readyStockPaymentAttempts) ListPending(ctx context.Context, limit int) ([]PaymentAttemptResponse, error) {
	if limit < 1 || limit > 100 {
		limit = 50
	}
	var attempts []PaymentAttempt
	if err := s.db.WithContext(ctx).Where("status IN ?", []string{PaymentAttemptSubmitted, PaymentAttemptAmountMismatch}).Order("created_at ASC").Limit(limit).Find(&attempts).Error; err != nil {
		return nil, err
	}
	result := make([]PaymentAttemptResponse, 0, len(attempts))
	for i := range attempts {
		result = append(result, toPaymentAttemptResponse(&attempts[i]))
	}
	return result, nil
}

func (s *readyStockPaymentAttempts) ListForOrder(ctx context.Context, customerID, orderID string) ([]PaymentAttemptResponse, error) {
	var count int64
	if err := s.db.WithContext(ctx).Model(&Order{}).Where("id = ? AND customer_id = ?", orderID, customerID).Count(&count).Error; err != nil {
		return nil, err
	}
	if count == 0 {
		return nil, ErrOrderNotFound
	}
	var attempts []PaymentAttempt
	if err := s.db.WithContext(ctx).Where("order_id = ? AND customer_id = ?", orderID, customerID).Order("created_at,id").Find(&attempts).Error; err != nil {
		return nil, err
	}
	result := make([]PaymentAttemptResponse, 0, len(attempts))
	for i := range attempts {
		result = append(result, toPaymentAttemptResponse(&attempts[i]))
	}
	return result, nil
}

func toPaymentAttemptResponse(attempt *PaymentAttempt) PaymentAttemptResponse {
	return PaymentAttemptResponse{ID: attempt.ID, OrderID: attempt.OrderID, Method: attempt.Method, Amount: attempt.Amount, SenderPhone: attempt.SenderPhone, Status: attempt.Status, ExternalReference: attempt.ExternalReference, RejectionReason: paymentAttemptText(attempt.RejectionReason), RejectionNote: paymentAttemptText(attempt.RejectionNote), ReplacesAttemptID: attempt.ReplacesAttemptID, CorrectionDeadline: attempt.CorrectionDeadline, CreatedAt: attempt.CreatedAt}
}

func optionalPaymentAttemptText(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

func paymentAttemptText(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}
