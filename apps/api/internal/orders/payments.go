package orders

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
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
	ErrInvalidPaymentAmount    = errors.New("invalid payment amount")
	ErrRefundExceedsPayment    = errors.New("refund exceeds verified payments")
	ErrInvalidParentPayment    = errors.New("parent payment is not a verified payment for this order")
	ErrPaymentExceedsAmountDue = errors.New("payment exceeds order amount due")
	ErrInvalidCODTransition    = errors.New("invalid COD settlement transition")
)

type PaymentRecord struct {
	ID                                   string  `gorm:"type:uuid;primaryKey" json:"id"`
	OrderID                              string  `gorm:"type:uuid;not null" json:"order_id"`
	ParentPaymentID                      *string `gorm:"type:uuid" json:"parent_payment_id,omitempty"`
	Kind                                 string  `json:"kind"`
	Amount                               int     `json:"amount"`
	Currency                             string  `json:"currency"`
	Method                               string  `json:"method"`
	Status                               string  `json:"status"`
	ExternalReference, Reason, ActorType string
	ActorID                              *string `gorm:"type:uuid"`
	IdempotencyKey                       string
	RequestHash                          string
	SettlementStage                      *string
	CreatedAt, UpdatedAt                 time.Time
}

func (PaymentRecord) TableName() string { return "payments" }

type PaymentCommand struct {
	Amount            int    `json:"amount"`
	Method            string `json:"method"`
	ExternalReference string `json:"external_reference"`
}
type RefundCommand struct {
	Amount                       int    `json:"amount"`
	ParentPaymentID              string `json:"parent_payment_id"`
	Reason                       string `json:"reason"`
	Policy                       string `json:"policy,omitempty"`
	IncludeDeliveryCharge        bool   `json:"include_delivery_charge,omitempty"`
	DeliveryChargeOverrideReason string `json:"delivery_charge_override_reason,omitempty"`
}

type RefundObligationResponse struct {
	ID            string    `json:"id"`
	OrderID       string    `json:"order_id"`
	OrderNumber   string    `json:"order_number"`
	SourceType    string    `json:"source_type"`
	Amount        int       `json:"amount"`
	SettledAmount int       `json:"settled_amount"`
	Status        string    `json:"status"`
	Reason        string    `json:"reason"`
	CreatedAt     time.Time `json:"created_at"`
}

type CODCollectionCommand struct {
	Amount            int    `json:"amount"`
	ExternalReference string `json:"external_reference"`
}

type CourierPayoutCommand struct {
	CollectionPaymentID string `json:"collection_payment_id"`
	ExternalReference   string `json:"external_reference"`
}

type ReadyStockFinancial interface {
	RecordPayment(context.Context, string, string, PaymentCommand, LifecycleActor) (*OrderResponse, error)
	RecordRefund(context.Context, string, string, RefundCommand, LifecycleActor) (*OrderResponse, error)
	RecordCODCollection(context.Context, string, string, CODCollectionCommand, LifecycleActor) (*OrderResponse, error)
	RecordCourierPayout(context.Context, string, string, CourierPayoutCommand, LifecycleActor) (*OrderResponse, error)
	ListRefundObligations(context.Context, string) ([]RefundObligationResponse, error)
}

type readyStockFinancial struct{ db *gorm.DB }

func NewReadyStockFinancial(db *gorm.DB) ReadyStockFinancial { return &readyStockFinancial{db: db} }

func (s *readyStockFinancial) ListRefundObligations(ctx context.Context, status string) ([]RefundObligationResponse, error) {
	query := s.db.WithContext(ctx).Table("refund_obligations ro").Select("ro.id,ro.order_id,o.order_number,ro.source_type,ro.amount,ro.settled_amount,ro.status,ro.reason,ro.created_at").Joins("JOIN orders o ON o.id=ro.order_id")
	if strings.TrimSpace(status) != "" {
		query = query.Where("ro.status = ?", strings.TrimSpace(status))
	}
	var result []RefundObligationResponse
	if err := query.Order("ro.created_at DESC,ro.id").Find(&result).Error; err != nil {
		return nil, err
	}
	return result, nil
}

func (s *readyStockFinancial) RecordPayment(ctx context.Context, orderID, key string, cmd PaymentCommand, actor LifecycleActor) (*OrderResponse, error) {
	if key == "" {
		return nil, ErrIdempotencyKeyRequired
	}
	if cmd.Amount <= 0 || cmd.Method == "" || cmd.Method == PaymentMethodCOD {
		return nil, ErrInvalidPaymentAmount
	}
	requestHash := operationRequestHash("payment", cmd)
	return s.record(ctx, orderID, key, "payment", requestHash, actor, func(tx *gorm.DB, order *Order) error {
		if order.OrderStatus == OrderStatusCancelled {
			return ErrInvalidPaymentTransition
		}
		if cmd.Amount > order.AmountDue {
			return ErrPaymentExceedsAmountDue
		}
		purpose := paymentPurpose(order, cmd.Amount)
		payment := PaymentRecord{ID: newLifecycleID(), OrderID: order.ID, Kind: "payment", Amount: cmd.Amount, Currency: "BDT", Method: cmd.Method, Status: "verified", ExternalReference: cmd.ExternalReference, ActorType: actor.Type, IdempotencyKey: key, RequestHash: requestHash}
		payment.ActorID = &actor.ID
		if err := tx.Create(&payment).Error; err != nil {
			return err
		}
		if err := recalculatePaymentSummary(tx, order, actor, key, "PaymentSettled"); err != nil {
			return err
		}
		_, err := documents.NewService(tx).IssueReceipt(ctx, order.ID, payment.ID, purpose, key+":receipt", documents.Actor{Type: actor.Type, ID: actor.ID})
		return err
	})
}

func (s *readyStockFinancial) RecordRefund(ctx context.Context, orderID, key string, cmd RefundCommand, actor LifecycleActor) (*OrderResponse, error) {
	if key == "" {
		return nil, ErrIdempotencyKeyRequired
	}
	if cmd.Amount <= 0 || cmd.Reason == "" {
		return nil, ErrInvalidPaymentAmount
	}
	if cmd.Policy != "" && cmd.Policy != "return" && cmd.Policy != "cancellation" && cmd.Policy != "correction" {
		return nil, ErrInvalidPaymentAmount
	}
	if cmd.IncludeDeliveryCharge && strings.TrimSpace(cmd.DeliveryChargeOverrideReason) == "" {
		return nil, ErrInvalidPaymentAmount
	}
	requestHash := operationRequestHash("refund", cmd)
	return s.record(ctx, orderID, key, "refund", requestHash, actor, func(tx *gorm.DB, order *Order) error {
		paid, refunded, err := paymentTotals(tx, order.ID)
		if err != nil {
			return err
		}
		if cmd.Amount > paid-refunded {
			return ErrRefundExceedsPayment
		}
		eligible := 0
		policy := cmd.Policy
		if policy == "" {
			if order.OrderStatus == OrderStatusCancelled {
				policy = "cancellation"
			} else {
				policy = "return"
			}
		}
		switch policy {
		case "cancellation":
			if order.OrderStatus != OrderStatusCancelled {
				return ErrRefundExceedsPayment
			}
			eligible = order.Total
		case "return":
			if err := tx.Table("return_items ri").Select("COALESCE(SUM(ri.refund_amount),0)").Joins("JOIN returns r ON r.id = ri.return_id").Where("r.order_id = ? AND ri.disposition IN ('sellable','damaged')", order.ID).Scan(&eligible).Error; err != nil {
				return err
			}
			if cmd.IncludeDeliveryCharge {
				eligible += order.DeliveryCharge
			}
		case "correction":
			// An explained admin correction is bounded by verified, unrefunded
			// money but is not tied to returned item quantities.
			eligible = refunded + cmd.Amount
		}
		if cmd.Amount > eligible-refunded {
			return ErrRefundExceedsPayment
		}
		reason := cmd.Reason
		if cmd.IncludeDeliveryCharge {
			reason += " | delivery charge override: " + strings.TrimSpace(cmd.DeliveryChargeOverrideReason)
		}
		refund := PaymentRecord{ID: newLifecycleID(), OrderID: order.ID, Kind: "refund", Amount: cmd.Amount, Currency: "BDT", Method: "manual", Status: "completed", Reason: reason, ActorType: actor.Type, IdempotencyKey: key, RequestHash: requestHash}
		refund.ActorID = &actor.ID
		if cmd.ParentPaymentID != "" {
			var parent PaymentRecord
			if err := tx.Where("id = ? AND order_id = ? AND kind = 'payment' AND status IN ('verified','completed')", cmd.ParentPaymentID, order.ID).First(&parent).Error; err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					return ErrInvalidParentPayment
				}
				return err
			}
			var allocated int
			if err := tx.Model(&PaymentRecord{}).Where("parent_payment_id = ? AND kind = 'refund' AND status = 'completed'", parent.ID).Select("COALESCE(SUM(amount),0)").Scan(&allocated).Error; err != nil {
				return err
			}
			if cmd.Amount > parent.Amount-allocated {
				return ErrRefundExceedsPayment
			}
			refund.ParentPaymentID = &cmd.ParentPaymentID
		}
		if err := tx.Create(&refund).Error; err != nil {
			return err
		}
		if err := settleRefundObligations(tx, order.ID, cmd.Amount); err != nil {
			return err
		}
		if err := documents.NewService(tx).EnsureCredit(ctx, order.ID, refunded+cmd.Amount, reason, key, documents.Actor{Type: actor.Type, ID: actor.ID}); err != nil {
			return err
		}
		if err := recalculatePaymentSummary(tx, order, actor, key, "RefundCompleted"); err != nil {
			return err
		}
		_, err = documents.NewService(tx).IssueRefundReceipt(ctx, order.ID, refund.ID, "refund", key+":refund-receipt", documents.Actor{Type: actor.Type, ID: actor.ID})
		return err
	})
}

func settleRefundObligations(tx *gorm.DB, orderID string, amount int) error {
	type obligation struct {
		ID                    string
		Amount, SettledAmount int
	}
	var due []obligation
	if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Table("refund_obligations").Where("order_id=? AND status IN ('due','partially_settled')", orderID).Order("created_at,id").Find(&due).Error; err != nil {
		return err
	}
	remaining := amount
	for _, item := range due {
		capacity := item.Amount - item.SettledAmount
		if capacity > remaining {
			capacity = remaining
		}
		if capacity <= 0 {
			continue
		}
		settled := item.SettledAmount + capacity
		status := "partially_settled"
		if settled == item.Amount {
			status = "settled"
		}
		if err := tx.Table("refund_obligations").Where("id=?", item.ID).Updates(map[string]any{"settled_amount": settled, "status": status, "updated_at": time.Now().UTC()}).Error; err != nil {
			return err
		}
		remaining -= capacity
		if remaining == 0 {
			break
		}
	}
	return nil
}

func (s *readyStockFinancial) RecordCODCollection(ctx context.Context, orderID, key string, cmd CODCollectionCommand, actor LifecycleActor) (*OrderResponse, error) {
	if key == "" {
		return nil, ErrIdempotencyKeyRequired
	}
	if cmd.Amount <= 0 {
		return nil, ErrInvalidPaymentAmount
	}
	hash := operationRequestHash("cod_collection", cmd)
	return s.record(ctx, orderID, key, "payment", hash, actor, func(tx *gorm.DB, order *Order) error {
		deliveryCompleted := order.DeliveryStatus == DeliveryStatusDelivered || order.DeliveryStatus == DeliveryStatusReturned
		if !isCODPlan(order.PaymentPlan) || !deliveryCompleted || cmd.Amount != order.AmountDue {
			return ErrInvalidCODTransition
		}
		settlementStage := "customer_collected"
		payment := PaymentRecord{ID: newLifecycleID(), OrderID: order.ID, Kind: "payment", Amount: cmd.Amount, Currency: "BDT", Method: PaymentMethodCOD, Status: "verified", ExternalReference: strings.TrimSpace(cmd.ExternalReference), ActorType: actor.Type, IdempotencyKey: key, RequestHash: hash, SettlementStage: &settlementStage}
		if actor.ID != "" {
			payment.ActorID = &actor.ID
		}
		if err := tx.Create(&payment).Error; err != nil {
			return err
		}
		if err := recalculatePaymentSummary(tx, order, actor, key, "CODCollected"); err != nil {
			return err
		}
		_, err := documents.NewService(tx).IssueReceipt(ctx, order.ID, payment.ID, "cash on delivery", key+":receipt", documents.Actor{Type: actor.Type, ID: actor.ID})
		return err
	})
}

func (s *readyStockFinancial) RecordCourierPayout(ctx context.Context, orderID, key string, cmd CourierPayoutCommand, actor LifecycleActor) (*OrderResponse, error) {
	if key == "" {
		return nil, ErrIdempotencyKeyRequired
	}
	hash := operationRequestHash("courier_payout", cmd)
	return s.record(ctx, orderID, key, "courier_payout", hash, actor, func(tx *gorm.DB, order *Order) error {
		if !isCODPlan(order.PaymentPlan) || order.PaymentStatus != PaymentStatusCODPayoutPending {
			return ErrInvalidCODTransition
		}
		var collection PaymentRecord
		query := tx.Where("order_id = ? AND kind = 'payment' AND method = ? AND settlement_stage = 'customer_collected'", order.ID, PaymentMethodCOD)
		if strings.TrimSpace(cmd.CollectionPaymentID) != "" {
			query = query.Where("id = ?", cmd.CollectionPaymentID)
		}
		if err := query.Order("created_at DESC").First(&collection).Error; err != nil {
			return ErrInvalidCODTransition
		}
		settlementStage := "courier_paid_out"
		payout := PaymentRecord{ID: newLifecycleID(), OrderID: order.ID, ParentPaymentID: &collection.ID, Kind: "courier_payout", Amount: collection.Amount, Currency: "BDT", Method: PaymentMethodCOD, Status: "completed", ExternalReference: strings.TrimSpace(cmd.ExternalReference), ActorType: actor.Type, IdempotencyKey: key, RequestHash: hash, SettlementStage: &settlementStage}
		if actor.ID != "" {
			payout.ActorID = &actor.ID
		}
		if err := tx.Create(&payout).Error; err != nil {
			return err
		}
		return recalculatePaymentSummary(tx, order, actor, key, "CourierPayoutReceived")
	})
}

func (s *readyStockFinancial) record(ctx context.Context, orderID, key, kind, requestHash string, actor LifecycleActor, fn func(*gorm.DB, *Order) error) (*OrderResponse, error) {
	var response OrderResponse
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := commandidempotency.Lock(ctx, tx, commandidempotency.ScopeOrderPayment, key); err != nil {
			return err
		}
		var existing PaymentRecord
		if err := tx.Where("idempotency_key = ?", key).First(&existing).Error; err == nil {
			if existing.OrderID != orderID || existing.Kind != kind || existing.RequestHash != requestHash {
				return inventory.ErrIdempotencyConflict
			}
			var order Order
			if err := tx.Preload("Items").First(&order, "id = ?", orderID).Error; err != nil {
				return err
			}
			response = ToOrderResponse(&order)
			return nil
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		var order Order
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Preload("Items").First(&order, "id = ?", orderID).Error; err != nil {
			return err
		}
		if err := fn(tx, &order); err != nil {
			return err
		}
		response = ToOrderResponse(&order)
		return nil
	})
	return &response, err
}

func operationRequestHash(operation string, command any) string {
	payload, _ := json.Marshal(struct {
		Operation string `json:"operation"`
		Command   any    `json:"command"`
	}{Operation: operation, Command: command})
	sum := sha256.Sum256(payload)
	return hex.EncodeToString(sum[:])
}

func paymentTotals(tx *gorm.DB, orderID string) (int, int, error) {
	var paid, refunded int
	if err := tx.Model(&PaymentRecord{}).Where("order_id = ? AND kind = 'payment' AND status IN ('verified','completed')", orderID).Select("COALESCE(SUM(amount),0)").Scan(&paid).Error; err != nil {
		return 0, 0, err
	}
	if err := tx.Model(&PaymentRecord{}).Where("order_id = ? AND kind = 'refund' AND status = 'completed'", orderID).Select("COALESCE(SUM(amount),0)").Scan(&refunded).Error; err != nil {
		return 0, 0, err
	}
	return paid, refunded, nil
}

func recalculatePaymentSummary(tx *gorm.DB, order *Order, actor LifecycleActor, key, event string) error {
	paid, refunded, err := paymentTotals(tx, order.ID)
	if err != nil {
		return err
	}
	net := paid - refunded
	due := order.Total - net
	if due < 0 {
		due = 0
	}
	if refunded > 0 {
		order.AmountDue = 0
		if net == 0 {
			order.PaymentStatus = PaymentStatusRefunded
		} else {
			order.PaymentStatus = PaymentStatusPartiallyRefunded
		}
	} else if due == 0 {
		order.AmountDue = 0
		// A preorder advance can cover the entire invoice. In that case
		// there is no courier collection to settle.
		awaitingPayout := order.PaymentPlan == PaymentPlanCODOnly
		if order.PaymentPlan == PaymentPlanAdvanceThenCOD {
			repo := SQLRepository{db: tx}
			awaitingPayout, err = repo.hasCODCollection(order.ID)
			if err != nil {
				return err
			}
		}
		if awaitingPayout {
			var payouts int64
			if err := tx.Model(&PaymentRecord{}).Where("order_id = ? AND kind = 'courier_payout' AND status = 'completed'", order.ID).Count(&payouts).Error; err != nil {
				return err
			}
			if payouts > 0 {
				order.PaymentStatus = PaymentStatusCODReceived
			} else {
				order.PaymentStatus = PaymentStatusCODPayoutPending
			}
		} else {
			order.PaymentStatus = PaymentStatusPaid
		}
	} else if paid > 0 {
		order.AmountDue = due
		order.PaymentStatus = PaymentStatusPartiallyPaid
	} else {
		order.AmountDue = due
	}
	if err := tx.Save(order).Error; err != nil {
		return err
	}
	if err := completeIfSettled(tx, order); err != nil {
		return err
	}
	payload := []byte(`{"order_id":"` + order.ID + `"}`)
	return tx.Create(&outboxEvent{ID: newLifecycleID(), EventType: event, AggregateType: "order", AggregateID: order.ID, Payload: payload}).Error
}

func isCODPlan(plan string) bool {
	return plan == PaymentPlanCODOnly || plan == PaymentPlanAdvanceThenCOD
}

func paymentPurpose(order *Order, amount int) string {
	if order.OrderType == OrderTypePreorder && order.AdvanceRequired > 0 && amount == order.AdvanceRequired {
		return "preorder advance"
	}
	if amount == order.AmountDue {
		return "full payment"
	}
	return "order payment"
}

func completeIfSettled(tx *gorm.DB, order *Order) error {
	var delivery deliveryRecord
	if err := tx.Where("order_id = ?", order.ID).First(&delivery).Error; err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return err
	}
	settled := order.PaymentStatus == PaymentStatusPaid || order.PaymentStatus == PaymentStatusCODReceived
	if delivery.Status == "delivered" && settled && canFinishDelivery(order) {
		now := time.Now().UTC()
		order.OrderStatus = OrderStatusCompleted
		order.CompletedAt = &now
		return tx.Save(order).Error
	}
	return nil
}
