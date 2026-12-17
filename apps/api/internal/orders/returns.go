package orders

import (
	"context"
	"errors"
	"sort"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	commandidempotency "trendmerch-api/internal/idempotency"
	"trendmerch-api/internal/inventory"
)

var (
	ErrInvalidReturnQuantity    = errors.New("invalid return quantity")
	ErrInvalidReturnDisposition = errors.New("invalid return disposition")
	ErrInvalidExchange          = errors.New("invalid replacement order for exchange")
)

type ReturnRecord struct {
	ID                 string       `gorm:"type:uuid;primaryKey" json:"id"`
	OrderID            string       `gorm:"type:uuid;not null" json:"order_id"`
	Status             string       `json:"status"`
	ActorType          string       `json:"actor_type"`
	ActorID            *string      `gorm:"type:uuid" json:"actor_id,omitempty"`
	ReplacementOrderID *string      `gorm:"type:uuid" json:"replacement_order_id,omitempty"`
	Reason             string       `json:"reason"`
	IdempotencyKey     string       `json:"-"`
	RequestHash        string       `json:"-"`
	CreatedAt          time.Time    `json:"created_at"`
	UpdatedAt          time.Time    `json:"updated_at"`
	Items              []ReturnItem `gorm:"foreignKey:ReturnID" json:"items"`
}

func (ReturnRecord) TableName() string { return "returns" }

type ReturnItem struct {
	ID           string    `gorm:"type:uuid;primaryKey" json:"id"`
	ReturnID     string    `json:"return_id"`
	OrderItemID  string    `json:"order_item_id"`
	Quantity     int       `json:"quantity"`
	Disposition  *string   `json:"disposition,omitempty"`
	RefundAmount int       `json:"refund_amount"`
	OrderItem    OrderItem `gorm:"foreignKey:OrderItemID" json:"-"`
}

func (ReturnItem) TableName() string { return "return_items" }

type ReturnItemCommand struct {
	OrderItemID string `json:"order_item_id"`
	Quantity    int    `json:"quantity"`
}
type RequestReturnCommand struct {
	Reason string              `json:"reason"`
	Items  []ReturnItemCommand `json:"items"`
}
type ReturnDispositionCommand struct {
	ReturnItemID string `json:"return_item_id"`
	Disposition  string `json:"disposition"`
}
type InspectReturnCommand struct {
	Items []ReturnDispositionCommand `json:"items"`
}
type LinkExchangeCommand struct {
	ReplacementOrderID string `json:"replacement_order_id"`
}

type ReadyStockReturns interface {
	List(context.Context, string) ([]ReturnRecord, error)
	Request(context.Context, string, string, RequestReturnCommand, LifecycleActor) (*ReturnRecord, error)
	Inspect(context.Context, string, string, InspectReturnCommand, LifecycleActor) (*ReturnRecord, error)
	LinkExchange(context.Context, string, string, LinkExchangeCommand, LifecycleActor) (*ReturnRecord, error)
}
type readyStockReturns struct{ db *gorm.DB }

func NewReadyStockReturns(db *gorm.DB) ReadyStockReturns { return &readyStockReturns{db: db} }

func (s *readyStockReturns) List(ctx context.Context, orderID string) ([]ReturnRecord, error) {
	repo := SQLRepository{db: s.db}
	return repo.listReturns(ctx, orderID)
}

func (s *readyStockReturns) Request(ctx context.Context, orderID, key string, cmd RequestReturnCommand, actor LifecycleActor) (*ReturnRecord, error) {
	if key == "" {
		return nil, ErrIdempotencyKeyRequired
	}
	if len(cmd.Items) == 0 {
		return nil, ErrInvalidReturnQuantity
	}
	seen := make(map[string]struct{}, len(cmd.Items))
	for _, item := range cmd.Items {
		if _, exists := seen[item.OrderItemID]; exists {
			return nil, ErrInvalidReturnQuantity
		}
		seen[item.OrderItemID] = struct{}{}
	}
	requestHash := returnRequestHash(cmd)
	var result ReturnRecord
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := commandidempotency.Lock(ctx, tx, commandidempotency.ScopeReturn, key); err != nil {
			return err
		}
		if err := tx.Preload("Items").Where("idempotency_key = ?", key).First(&result).Error; err == nil {
			if result.OrderID != orderID || result.RequestHash != requestHash {
				return inventory.ErrIdempotencyConflict
			}
			return nil
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		var order Order
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Preload("Items").First(&order, "id = ?", orderID).Error; err != nil {
			return err
		}
		if order.DeliveryStatus != DeliveryStatusDeliveryFailed && order.DeliveryStatus != DeliveryStatusShipped && order.DeliveryStatus != DeliveryStatusDelivered && order.DeliveryStatus != DeliveryStatusReturned {
			return ErrInvalidOrderTransition
		}
		byID := map[string]OrderItem{}
		for _, item := range order.Items {
			byID[item.ID] = item
		}
		result = ReturnRecord{ID: newLifecycleID(), OrderID: orderID, Status: "requested", ActorType: actor.Type, Reason: cmd.Reason, IdempotencyKey: key, RequestHash: requestHash}
		result.ActorID = &actor.ID
		for _, requested := range cmd.Items {
			item, ok := byID[requested.OrderItemID]
			if !ok || requested.Quantity <= 0 {
				return ErrInvalidReturnQuantity
			}
			var prior int
			if err := tx.Model(&ReturnItem{}).Where("order_item_id = ? AND disposition IS DISTINCT FROM ?", item.ID, "rejected").Select("COALESCE(SUM(quantity),0)").Scan(&prior).Error; err != nil {
				return err
			}
			if prior+requested.Quantity > item.Quantity {
				return ErrInvalidReturnQuantity
			}
			result.Items = append(result.Items, ReturnItem{ID: newLifecycleID(), ReturnID: result.ID, OrderItemID: item.ID, Quantity: requested.Quantity})
		}
		if err := tx.Create(&result).Error; err != nil {
			return err
		}
		payload := []byte(`{"order_id":"` + orderID + `","return_id":"` + result.ID + `"}`)
		return tx.Create(&outboxEvent{ID: newLifecycleID(), EventType: "ReturnRequested", AggregateType: "return", AggregateID: result.ID, Payload: payload}).Error
	})
	return &result, err
}

func (s *readyStockReturns) Inspect(ctx context.Context, returnID, key string, cmd InspectReturnCommand, actor LifecycleActor) (*ReturnRecord, error) {
	if key == "" {
		return nil, ErrIdempotencyKeyRequired
	}
	if len(cmd.Items) == 0 {
		return nil, ErrInvalidReturnDisposition
	}
	seen := make(map[string]struct{}, len(cmd.Items))
	for _, item := range cmd.Items {
		if item.ReturnItemID == "" {
			return nil, ErrInvalidReturnDisposition
		}
		if _, exists := seen[item.ReturnItemID]; exists {
			return nil, ErrInvalidReturnDisposition
		}
		seen[item.ReturnItemID] = struct{}{}
	}
	requestHash := inspectReturnRequestHash(cmd)
	var result ReturnRecord
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := commandidempotency.Lock(ctx, tx, commandidempotency.ScopeReturn, key); err != nil {
			return err
		}
		var prior lifecycleTransition
		if err := tx.Where("idempotency_key = ?", key).First(&prior).Error; err == nil {
			if prior.AggregateID != returnID || prior.RequestHash != requestHash {
				return inventory.ErrIdempotencyConflict
			}
			return tx.Preload("Items").First(&result, "id = ?", returnID).Error
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Preload("Items.OrderItem").First(&result, "id = ?", returnID).Error; err != nil {
			return err
		}
		if result.Status != "requested" && result.Status != "received" {
			return ErrInvalidOrderTransition
		}
		dispositions := map[string]string{}
		for _, item := range cmd.Items {
			if item.Disposition != "sellable" && item.Disposition != "damaged" && item.Disposition != "rejected" {
				return ErrInvalidReturnDisposition
			}
			dispositions[item.ReturnItemID] = item.Disposition
		}
		if len(dispositions) != len(result.Items) {
			return ErrInvalidReturnDisposition
		}
		stock := inventory.NewSQLStore(tx)
		for i := range result.Items {
			disposition, ok := dispositions[result.Items[i].ID]
			if !ok {
				return ErrInvalidReturnDisposition
			}
			result.Items[i].Disposition = &disposition
			refundAmount := 0
			if disposition == "sellable" || disposition == "damaged" {
				refundAmount = result.Items[i].Quantity * result.Items[i].OrderItem.UnitPrice
			}
			result.Items[i].RefundAmount = refundAmount
			if err := tx.Model(&result.Items[i]).Updates(map[string]any{"disposition": disposition, "refund_amount": refundAmount}).Error; err != nil {
				return err
			}
			if disposition == "sellable" {
				if result.Items[i].OrderItem.VariantID == nil {
					return ErrInvalidReturnDisposition
				}
				_, err := stock.ApplyMovement(ctx, inventory.MovementCommand{VariantID: *result.Items[i].OrderItem.VariantID, LocationID: inventory.DefaultLocationID, QuantityDelta: result.Items[i].Quantity, Reason: inventory.MovementReturnToStock, SourceType: "return_item", SourceID: result.Items[i].ID, IdempotencyKey: key + ":restock:" + result.Items[i].ID, Actor: inventory.Actor{Type: actor.Type, ID: actor.ID}})
				if err != nil {
					return err
				}
			}
		}
		result.Status = "inspected"
		if err := tx.Model(&result).Update("status", "inspected").Error; err != nil {
			return err
		}
		var orderedQuantity, acceptedQuantity int
		if err := tx.Model(&OrderItem{}).Where("order_id = ? AND fulfillment_type = 'stock'", result.OrderID).Select("COALESCE(SUM(quantity),0)").Scan(&orderedQuantity).Error; err != nil {
			return err
		}
		if err := tx.Table("return_items ri").Joins("JOIN returns r ON r.id=ri.return_id").Where("r.order_id = ? AND ri.disposition IN ('sellable','damaged')", result.OrderID).Select("COALESCE(SUM(ri.quantity),0)").Scan(&acceptedQuantity).Error; err != nil {
			return err
		}
		if acceptedQuantity > 0 {
			orderStatus := OrderStatusPartiallyReturned
			fullyReturned := orderedQuantity > 0 && acceptedQuantity >= orderedQuantity
			if fullyReturned {
				orderStatus = OrderStatusReturned
			}
			now := time.Now().UTC()
			orderUpdates := map[string]any{"order_status": orderStatus, "updated_at": now}
			if fullyReturned {
				orderUpdates["delivery_status"] = DeliveryStatusReturned
			}
			if err := tx.Model(&Order{}).Where("id = ?", result.OrderID).Updates(orderUpdates).Error; err != nil {
				return err
			}
			if fullyReturned {
				if err := tx.Model(&deliveryRecord{}).Where("order_id = ?", result.OrderID).Updates(map[string]any{"status": "returned", "returned_at": now, "updated_at": now}).Error; err != nil {
					return err
				}
			}
		}
		from, keyCopy, actorID := "requested", key, actor.ID
		transition := lifecycleTransition{ID: newLifecycleID(), AggregateType: "return", AggregateID: returnID, FromState: &from, ToState: "inspected", ActorType: actor.Type, ActorID: &actorID, IdempotencyKey: &keyCopy, RequestHash: requestHash}
		if err := tx.Create(&transition).Error; err != nil {
			return err
		}
		payload := []byte(`{"return_id":"` + returnID + `"}`)
		return tx.Create(&outboxEvent{ID: newLifecycleID(), EventType: "ReturnInspected", AggregateType: "return", AggregateID: returnID, Payload: payload}).Error
	})
	return &result, err
}

func (s *readyStockReturns) LinkExchange(ctx context.Context, returnID, key string, cmd LinkExchangeCommand, actor LifecycleActor) (*ReturnRecord, error) {
	if key == "" {
		return nil, ErrIdempotencyKeyRequired
	}
	if cmd.ReplacementOrderID == "" {
		return nil, ErrInvalidExchange
	}
	requestHash := operationRequestHash("exchange_link", cmd)
	var result ReturnRecord
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := commandidempotency.Lock(ctx, tx, commandidempotency.ScopeReturn, key); err != nil {
			return err
		}
		var prior lifecycleTransition
		if err := tx.Where("idempotency_key = ?", key).First(&prior).Error; err == nil {
			if prior.AggregateID != returnID || prior.RequestHash != requestHash {
				return inventory.ErrIdempotencyConflict
			}
			return tx.Preload("Items").First(&result, "id = ?", returnID).Error
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).Preload("Items").First(&result, "id = ?", returnID).Error; err != nil {
			return err
		}
		if result.ReplacementOrderID != nil {
			return ErrInvalidExchange
		}
		var original, replacement Order
		if err := tx.First(&original, "id = ?", result.OrderID).Error; err != nil {
			return err
		}
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&replacement, "id = ?", cmd.ReplacementOrderID).Error; err != nil {
			return ErrInvalidExchange
		}
		if replacement.ID == original.ID || replacement.OrderStatus != OrderStatusPendingConfirmation || replacement.CustomerPhoneNormalized != original.CustomerPhoneNormalized {
			return ErrInvalidExchange
		}
		result.ReplacementOrderID = &replacement.ID
		if err := tx.Model(&result).Update("replacement_order_id", replacement.ID).Error; err != nil {
			return err
		}
		from, keyCopy := result.Status, key
		transition := lifecycleTransition{ID: newLifecycleID(), AggregateType: "return", AggregateID: returnID, FromState: &from, ToState: "exchange_linked", ActorType: actor.Type, IdempotencyKey: &keyCopy, RequestHash: requestHash}
		if actor.ID != "" {
			transition.ActorID = &actor.ID
		}
		if err := tx.Create(&transition).Error; err != nil {
			return err
		}
		payload := []byte(`{"return_id":"` + returnID + `","replacement_order_id":"` + replacement.ID + `"}`)
		return tx.Create(&outboxEvent{ID: newLifecycleID(), EventType: "ExchangeLinked", AggregateType: "return", AggregateID: returnID, Payload: payload}).Error
	})
	return &result, err
}

func returnRequestHash(command RequestReturnCommand) string {
	copyCommand := command
	copyCommand.Items = append([]ReturnItemCommand(nil), command.Items...)
	sort.Slice(copyCommand.Items, func(i, j int) bool { return copyCommand.Items[i].OrderItemID < copyCommand.Items[j].OrderItemID })
	return operationRequestHash("return_request", copyCommand)
}

func inspectReturnRequestHash(command InspectReturnCommand) string {
	copyCommand := command
	copyCommand.Items = append([]ReturnDispositionCommand(nil), command.Items...)
	sort.Slice(copyCommand.Items, func(i, j int) bool { return copyCommand.Items[i].ReturnItemID < copyCommand.Items[j].ReturnItemID })
	return operationRequestHash("return_inspect", copyCommand)
}
