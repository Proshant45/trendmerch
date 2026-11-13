package inventory

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	commandidempotency "trendmerch-api/internal/idempotency"
)

type SQLStore struct{ db *gorm.DB }

func NewSQLStore(db *gorm.DB) *SQLStore { return &SQLStore{db: db} }

type idempotencyRecord struct {
	Key, Operation, RequestHash, ResourceType string
	ResourceID                                *string `gorm:"type:uuid"`
	CreatedAt                                 time.Time
}

type inventoryOutboxEvent struct {
	ID, EventType, AggregateType, AggregateID string
	Payload                                   []byte `gorm:"type:jsonb"`
	OccurredAt                                time.Time
}

func (inventoryOutboxEvent) TableName() string { return "outbox_events" }

func (idempotencyRecord) TableName() string { return "idempotency_records" }

func commandHash(value any) string {
	payload, _ := json.Marshal(value)
	sum := sha256.Sum256(payload)
	return hex.EncodeToString(sum[:])
}

func (s *SQLStore) ApplyMovement(ctx context.Context, cmd MovementCommand) (*Balance, error) {
	var result Balance
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := commandidempotency.Lock(ctx, tx, commandidempotency.ScopeInventory, cmd.IdempotencyKey); err != nil {
			return err
		}
		hash := commandHash(cmd)
		var prior idempotencyRecord
		err := tx.Where("key = ?", cmd.IdempotencyKey).First(&prior).Error
		if err == nil {
			if prior.Operation != "inventory.movement" || prior.RequestHash != hash {
				return ErrIdempotencyConflict
			}
			return tx.Where("variant_id = ? AND location_id = ?", cmd.VariantID, cmd.LocationID).First(&result).Error
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		if err := lockVariant(tx, cmd.VariantID); err != nil {
			return err
		}

		if err := ensureAndLockBalance(tx, cmd.VariantID, cmd.LocationID, &result); err != nil {
			return err
		}
		if cmd.Reason == MovementInitialStock {
			var priorMovements int64
			if err := tx.Model(&Movement{}).Where("variant_id = ? AND location_id = ?", cmd.VariantID, cmd.LocationID).Count(&priorMovements).Error; err != nil {
				return err
			}
			if priorMovements > 0 {
				return ErrInitialStockAlreadySet
			}
		}
		if result.OnHandQuantity+cmd.QuantityDelta < 0 {
			return ErrInsufficientOnHand
		}
		result.OnHandQuantity += cmd.QuantityDelta
		result.UpdatedAt = time.Now().UTC()
		if err := tx.Save(&result).Error; err != nil {
			return err
		}

		movementID := mustUUID()
		movement := Movement{ID: movementID, VariantID: cmd.VariantID, LocationID: cmd.LocationID, QuantityDelta: cmd.QuantityDelta, ResultingOnHandQuantity: result.OnHandQuantity, Reason: cmd.Reason, Note: cmd.Note, SourceType: cmd.SourceType, ActorType: cmd.Actor.Type, IdempotencyKey: cmd.IdempotencyKey}
		if cmd.SourceID != "" {
			movement.SourceID = &cmd.SourceID
		}
		if cmd.Actor.ID != "" {
			movement.ActorID = &cmd.Actor.ID
		}
		if err := tx.Create(&movement).Error; err != nil {
			return err
		}
		if err := tx.Create(&idempotencyRecord{Key: cmd.IdempotencyKey, Operation: "inventory.movement", RequestHash: hash, ResourceType: "inventory_movement", ResourceID: &movementID}).Error; err != nil {
			return err
		}
		return createInventoryEvent(tx, "InventoryMovementPosted", "inventory_movement", movementID, map[string]any{"variant_id": cmd.VariantID, "location_id": cmd.LocationID, "quantity_delta": cmd.QuantityDelta, "reason": cmd.Reason})
	})
	return &result, err
}

func (s *SQLStore) Reserve(ctx context.Context, cmd ReserveCommand) (*Reservation, *Balance, error) {
	var reservation Reservation
	var balance Balance
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := commandidempotency.Lock(ctx, tx, commandidempotency.ScopeInventory, cmd.IdempotencyKey); err != nil {
			return err
		}
		hash := commandHash(cmd)
		var prior idempotencyRecord
		err := tx.Where("key = ?", cmd.IdempotencyKey).First(&prior).Error
		if err == nil {
			if prior.Operation != "inventory.reserve" || prior.RequestHash != hash || prior.ResourceID == nil {
				return ErrIdempotencyConflict
			}
			if err := tx.First(&reservation, "id = ?", *prior.ResourceID).Error; err != nil {
				return err
			}
			return tx.Where("variant_id = ? AND location_id = ?", reservation.VariantID, reservation.LocationID).First(&balance).Error
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		if err := lockVariant(tx, cmd.VariantID); err != nil {
			return err
		}
		if err := ensureAndLockBalance(tx, cmd.VariantID, cmd.LocationID, &balance); err != nil {
			return err
		}
		if balance.AvailableQuantity() < cmd.Quantity {
			return ErrInsufficientAvailable
		}
		reservationID := mustUUID()
		reservation = Reservation{ID: reservationID, OrderItemID: cmd.OrderItemID, VariantID: cmd.VariantID, LocationID: cmd.LocationID, Quantity: cmd.Quantity, State: ReservationActive, IdempotencyKey: cmd.IdempotencyKey}
		if err := tx.Create(&reservation).Error; err != nil {
			return err
		}
		balance.ReservedQuantity += cmd.Quantity
		balance.UpdatedAt = time.Now().UTC()
		if err := tx.Save(&balance).Error; err != nil {
			return err
		}
		if err := tx.Create(&idempotencyRecord{Key: cmd.IdempotencyKey, Operation: "inventory.reserve", RequestHash: hash, ResourceType: "stock_reservation", ResourceID: &reservationID}).Error; err != nil {
			return err
		}
		return createInventoryEvent(tx, "StockReserved", "stock_reservation", reservationID, map[string]any{"variant_id": cmd.VariantID, "location_id": cmd.LocationID, "quantity": cmd.Quantity})
	})
	return &reservation, &balance, err
}

func (s *SQLStore) Release(ctx context.Context, cmd ReservationCommand) (*Reservation, *Balance, error) {
	return s.transitionReservation(ctx, cmd, ReservationReleased)
}

func (s *SQLStore) Consume(ctx context.Context, cmd ReservationCommand) (*Reservation, *Balance, error) {
	return s.transitionReservation(ctx, cmd, ReservationConsumed)
}

func (s *SQLStore) transitionReservation(ctx context.Context, cmd ReservationCommand, target string) (*Reservation, *Balance, error) {
	var reservation Reservation
	var balance Balance
	operation := "inventory." + target
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := commandidempotency.Lock(ctx, tx, commandidempotency.ScopeInventory, cmd.IdempotencyKey); err != nil {
			return err
		}
		hash := commandHash(cmd)
		var prior idempotencyRecord
		err := tx.Where("key = ?", cmd.IdempotencyKey).First(&prior).Error
		if err == nil {
			if prior.Operation != operation || prior.RequestHash != hash {
				return ErrIdempotencyConflict
			}
			if err := tx.First(&reservation, "id = ?", cmd.ReservationID).Error; err != nil {
				return err
			}
			return tx.Where("variant_id = ? AND location_id = ?", reservation.VariantID, reservation.LocationID).First(&balance).Error
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).First(&reservation, "id = ?", cmd.ReservationID).Error; err != nil {
			return err
		}
		if reservation.State != ReservationActive {
			return ErrReservationNotActive
		}
		if err := lockVariant(tx, reservation.VariantID); err != nil {
			return err
		}
		if err := ensureAndLockBalance(tx, reservation.VariantID, reservation.LocationID, &balance); err != nil {
			return err
		}
		if balance.ReservedQuantity < reservation.Quantity {
			return ErrReservationNotActive
		}
		now := time.Now().UTC()
		balance.ReservedQuantity -= reservation.Quantity
		reservation.State = target
		if target == ReservationReleased {
			reservation.ReleasedAt = &now
		} else {
			if balance.OnHandQuantity < reservation.Quantity {
				return ErrInsufficientOnHand
			}
			balance.OnHandQuantity -= reservation.Quantity
			reservation.ConsumedAt = &now
			movement := Movement{ID: mustUUID(), VariantID: reservation.VariantID, LocationID: reservation.LocationID, QuantityDelta: -reservation.Quantity, ResultingOnHandQuantity: balance.OnHandQuantity, Reason: MovementDispatch, SourceType: "stock_reservation", SourceID: &reservation.ID, ActorType: cmd.Actor.Type, IdempotencyKey: cmd.IdempotencyKey + ":movement"}
			if cmd.Actor.ID != "" {
				movement.ActorID = &cmd.Actor.ID
			}
			if err := tx.Create(&movement).Error; err != nil {
				return err
			}
		}
		balance.UpdatedAt = now
		if err := tx.Save(&reservation).Error; err != nil {
			return err
		}
		if err := tx.Save(&balance).Error; err != nil {
			return err
		}
		resourceID := reservation.ID
		if err := tx.Create(&idempotencyRecord{Key: cmd.IdempotencyKey, Operation: operation, RequestHash: hash, ResourceType: "stock_reservation", ResourceID: &resourceID}).Error; err != nil {
			return err
		}
		eventType := "StockReleased"
		if target == ReservationConsumed {
			eventType = "StockConsumed"
		}
		return createInventoryEvent(tx, eventType, "stock_reservation", reservation.ID, map[string]any{"variant_id": reservation.VariantID, "location_id": reservation.LocationID, "quantity": reservation.Quantity})
	})
	return &reservation, &balance, err
}

func (s *SQLStore) Reconcile(ctx context.Context, variantID, locationID string) (*Reconciliation, error) {
	var balance Balance
	if err := s.db.WithContext(ctx).Where("variant_id = ? AND location_id = ?", variantID, locationID).First(&balance).Error; err != nil {
		return nil, err
	}
	var movementTotal, reservationTotal int
	if err := s.db.WithContext(ctx).Model(&Movement{}).Where("variant_id = ? AND location_id = ?", variantID, locationID).Select("COALESCE(SUM(quantity_delta), 0)").Scan(&movementTotal).Error; err != nil {
		return nil, err
	}
	if err := s.db.WithContext(ctx).Model(&Reservation{}).Where("variant_id = ? AND location_id = ? AND state = ?", variantID, locationID, ReservationActive).Select("COALESCE(SUM(quantity), 0)").Scan(&reservationTotal).Error; err != nil {
		return nil, err
	}
	return &Reconciliation{VariantID: variantID, LocationID: locationID, CachedOnHand: balance.OnHandQuantity, MovementOnHand: movementTotal, CachedReserved: balance.ReservedQuantity, ActiveReserved: reservationTotal}, nil
}

func ensureAndLockBalance(tx *gorm.DB, variantID, locationID string, balance *Balance) error {
	seed := Balance{VariantID: variantID, LocationID: locationID}
	if err := tx.Clauses(clause.OnConflict{DoNothing: true}).Create(&seed).Error; err != nil {
		return err
	}
	return tx.Clauses(clause.Locking{Strength: "UPDATE"}).Where("variant_id = ? AND location_id = ?", variantID, locationID).First(balance).Error
}

func lockVariant(tx *gorm.DB, variantID string) error {
	var variant struct{ ID string }
	return tx.Table("product_variants").
		Clauses(clause.Locking{Strength: "UPDATE"}).
		Select("id").
		Where("id = ?", variantID).
		Take(&variant).Error
}

func createInventoryEvent(tx *gorm.DB, eventType, aggregateType, aggregateID string, body any) error {
	payload, err := json.Marshal(body)
	if err != nil {
		return err
	}
	return tx.Create(&inventoryOutboxEvent{ID: mustUUID(), EventType: eventType, AggregateType: aggregateType, AggregateID: aggregateID, Payload: payload, OccurredAt: time.Now().UTC()}).Error
}

func mustUUID() string {
	id, err := uuid.NewV7()
	if err != nil {
		panic(err)
	}
	return id.String()
}
