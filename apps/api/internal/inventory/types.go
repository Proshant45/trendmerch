package inventory

import "time"

const (
	DefaultLocationID          = "00000000-0000-0000-0000-000000000001"
	MovementInitialStock       = "initial_stock"
	MovementRestock            = "restock"
	MovementCorrectionIncrease = "correction_increase"
	MovementCorrectionDecrease = "correction_decrease"
	MovementDispatch           = "dispatch"
	MovementReturnToStock      = "return_to_stock"
	MovementDamage             = "damage"
	MovementLoss               = "loss"

	ReservationActive   = "active"
	ReservationReleased = "released"
	ReservationConsumed = "consumed"
)

type Actor struct {
	Type string
	ID   string
}

type Balance struct {
	VariantID        string    `gorm:"type:uuid;primaryKey" json:"variant_id"`
	LocationID       string    `gorm:"type:uuid;primaryKey" json:"location_id"`
	OnHandQuantity   int       `json:"on_hand_quantity"`
	ReservedQuantity int       `json:"reserved_quantity"`
	UpdatedAt        time.Time `json:"updated_at"`
}

func (Balance) TableName() string { return "inventory_balances" }

func (b Balance) AvailableQuantity() int {
	available := b.OnHandQuantity - b.ReservedQuantity
	if available < 0 {
		return 0
	}
	return available
}

func (b Balance) HasShortage() bool { return b.ReservedQuantity > b.OnHandQuantity }

type Movement struct {
	ID                      string    `gorm:"type:uuid;primaryKey" json:"id"`
	VariantID               string    `gorm:"type:uuid;not null" json:"variant_id"`
	LocationID              string    `gorm:"type:uuid;not null" json:"location_id"`
	QuantityDelta           int       `json:"quantity_delta"`
	ResultingOnHandQuantity int       `json:"resulting_on_hand_quantity"`
	Reason                  string    `json:"reason"`
	Note                    string    `json:"note,omitempty"`
	SourceType              string    `json:"source_type,omitempty"`
	SourceID                *string   `gorm:"type:uuid" json:"source_id,omitempty"`
	ActorType               string    `json:"actor_type"`
	ActorID                 *string   `gorm:"type:uuid" json:"actor_id,omitempty"`
	IdempotencyKey          string    `json:"idempotency_key"`
	CreatedAt               time.Time `json:"created_at"`
}

func (Movement) TableName() string { return "inventory_movements" }

type Reservation struct {
	ID             string     `gorm:"type:uuid;primaryKey" json:"id"`
	OrderItemID    string     `gorm:"type:uuid;not null" json:"order_item_id"`
	VariantID      string     `gorm:"type:uuid;not null" json:"variant_id"`
	LocationID     string     `gorm:"type:uuid;not null" json:"location_id"`
	Quantity       int        `json:"quantity"`
	State          string     `json:"state"`
	IdempotencyKey string     `json:"idempotency_key"`
	CreatedAt      time.Time  `json:"created_at"`
	ReleasedAt     *time.Time `json:"released_at,omitempty"`
	ConsumedAt     *time.Time `json:"consumed_at,omitempty"`
}

func (Reservation) TableName() string { return "stock_reservations" }

type MovementCommand struct {
	VariantID, LocationID                              string
	QuantityDelta                                      int
	Reason, Note, SourceType, SourceID, IdempotencyKey string
	Actor                                              Actor
}

type ReserveCommand struct {
	OrderItemID, VariantID, LocationID string
	Quantity                           int
	IdempotencyKey                     string
	Actor                              Actor
}

type ReservationCommand struct {
	ReservationID, IdempotencyKey string
	Actor                         Actor
}

type Reconciliation struct {
	VariantID, LocationID          string
	CachedOnHand, MovementOnHand   int
	CachedReserved, ActiveReserved int
}

func (r Reconciliation) Matches() bool {
	return r.CachedOnHand == r.MovementOnHand && r.CachedReserved == r.ActiveReserved
}
