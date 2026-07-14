package orders

import (
	"context"
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"trendmerch-api/internal/documents"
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
}

type readyStockPaymentAttempts struct{ db *gorm.DB }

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
		if err := tx.Where("idempotency_key = ?", key).First(&result).Error; err == nil {
			if result.OrderID != orderID || result.CustomerID != customerID || result.RequestHash != hash {
				return inventory.ErrIdempotencyConflict
			}
			return nil
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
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
		status := PaymentAttemptSubmitted
		if cmd.Amount != expectedPaymentAttemptAmount(&order) {
			status = PaymentAttemptAmountMismatch
		}
		result = PaymentAttempt{ID: newLifecycleID(), OrderID: order.ID, CustomerID: customerID, Method: method, Amount: cmd.Amount, Currency: "BDT", SenderPhone: strings.TrimSpace(cmd.SenderPhone), ExternalReference: strings.TrimSpace(cmd.ExternalReference), Status: status, IdempotencyKey: key, RequestHash: hash, ActorType: "customer"}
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
		if err := tx.Save(&result).Error; err != nil {
			return err
		}
		if err := tx.Create(&paymentAttemptCommand{ID: newLifecycleID(), PaymentAttemptID: result.ID, IdempotencyKey: key, Operation: "reject", RequestHash: hash}).Error; err != nil {
			return err
		}
		if err := tx.Model(&Order{}).Where("id = ? AND payment_status = ?", result.OrderID, PaymentStatusPendingVerification).Update("payment_status", PaymentStatusRejected).Error; err != nil {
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

func toPaymentAttemptResponse(attempt *PaymentAttempt) PaymentAttemptResponse {
	return PaymentAttemptResponse{ID: attempt.ID, OrderID: attempt.OrderID, Method: attempt.Method, Amount: attempt.Amount, SenderPhone: attempt.SenderPhone, Status: attempt.Status, ExternalReference: attempt.ExternalReference, RejectionReason: paymentAttemptText(attempt.RejectionReason), RejectionNote: paymentAttemptText(attempt.RejectionNote)}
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
