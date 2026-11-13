package inventory

import "time"

type VariantRow struct {
	VariantID           string `json:"variant_id"`
	ProductID           string `json:"product_id"`
	ProductName         string `json:"product_name"`
	SKU                 string `json:"sku"`
	Combination         string `json:"combination"`
	ResolvedPrice       int    `json:"resolved_price"`
	PriceOverride       *int   `json:"price_override"`
	ShippingWeightGrams *int   `json:"shipping_weight_grams"`
	OnHandQuantity      int    `json:"on_hand_quantity"`
	ReservedQuantity    int    `json:"reserved_quantity"`
	AvailableQuantity   int    `json:"available_quantity"`
	VariantActive       bool   `json:"variant_active"`
	ProductStatus       string `json:"product_status"`
	HasMovements        bool   `json:"has_movements"`
}

type AdjustmentRequest struct {
	VariantID     string `json:"variant_id" binding:"required"`
	QuantityDelta int    `json:"quantity_delta" binding:"required"`
	Reason        string `json:"reason" binding:"required"`
	Note          string `json:"note"`
}

type ReconciliationRow struct {
	VariantID      string `json:"variant_id"`
	LocationID     string `json:"location_id"`
	ProductName    string `json:"product_name"`
	SKU            string `json:"sku"`
	Combination    string `json:"combination"`
	CachedOnHand   int    `json:"cached_on_hand"`
	MovementOnHand int    `json:"movement_on_hand"`
	CachedReserved int    `json:"cached_reserved"`
	ActiveReserved int    `json:"active_reserved"`
}

type MovementRow struct {
	ID                      string    `json:"id"`
	VariantID               string    `json:"variant_id"`
	ProductID               string    `json:"product_id"`
	ProductName             string    `json:"product_name"`
	SKU                     string    `json:"sku"`
	Combination             string    `json:"combination"`
	LocationID              string    `json:"location_id"`
	LocationName            string    `json:"location_name"`
	QuantityDelta           int       `json:"quantity_delta"`
	ResultingOnHandQuantity int       `json:"resulting_on_hand_quantity"`
	Reason                  string    `json:"reason"`
	Note                    *string   `json:"note,omitempty"`
	SourceType              *string   `json:"source_type,omitempty"`
	SourceID                *string   `json:"source_id,omitempty"`
	SourceReference         *string   `json:"source_reference,omitempty"`
	ActorType               string    `json:"actor_type"`
	ActorID                 *string   `json:"actor_id,omitempty"`
	ActorName               *string   `json:"actor_name,omitempty"`
	CreatedAt               time.Time `json:"created_at"`
}

type ReservationRow struct {
	ID           string     `json:"id"`
	OrderItemID  string     `json:"order_item_id"`
	OrderID      string     `json:"order_id"`
	OrderNumber  string     `json:"order_number"`
	VariantID    string     `json:"variant_id"`
	ProductID    string     `json:"product_id"`
	ProductName  string     `json:"product_name"`
	SKU          string     `json:"sku"`
	Combination  string     `json:"combination"`
	LocationID   string     `json:"location_id"`
	LocationName string     `json:"location_name"`
	Quantity     int        `json:"quantity"`
	State        string     `json:"state"`
	CreatedAt    time.Time  `json:"created_at"`
	ReleasedAt   *time.Time `json:"released_at,omitempty"`
	ConsumedAt   *time.Time `json:"consumed_at,omitempty"`
}

// ReadFilter describes the inventory read models exposed to staff.
type ReadFilter struct {
	Page, Limit                                                int
	Search, Stock, Active, ProductID, Reason, Direction, State string
}

type Page[T any] struct {
	Data  []T   `json:"data"`
	Total int64 `json:"total"`
	Page  int   `json:"page"`
	Limit int   `json:"limit"`
}
