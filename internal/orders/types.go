package orders

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// --- Constants ---

const (
	OrderTypeReadyStock = "ready_stock"
	OrderTypePreorder   = "preorder"
	OrderTypeCustom     = "custom"
	OrderTypeBulk       = "bulk"
	OrderTypeManual     = "manual"
)

const (
	PaymentPlanCODOnly           = "cod_only"
	PaymentPlanFullPrepaid       = "full_prepaid"
	PaymentPlanAdvanceThenCOD    = "advance_then_cod"
	PaymentPlanAdvanceThenManual = "advance_then_manual"
	PaymentPlanManualFull        = "manual_full"
)

const (
	PaymentStatusUnpaid              = "unpaid"
	PaymentStatusPendingVerification = "pending_verification"
	PaymentStatusAdvancePaid         = "advance_paid"
	PaymentStatusPartiallyPaid       = "partially_paid"
	PaymentStatusPaid                = "paid"
	PaymentStatusCODPending          = "cod_pending"
	PaymentStatusCODCollected        = "cod_collected"
	PaymentStatusCODPayoutPending    = "cod_payout_pending"
	PaymentStatusCODReceived         = "cod_received"
	PaymentStatusRejected            = "rejected"
	PaymentStatusRefunded            = "refunded"
)

const (
	OrderStatusPendingConfirmation = "pending_confirmation"
	OrderStatusConfirmed           = "confirmed"
	OrderStatusProcessing          = "processing"
	OrderStatusProductionPending   = "production_pending"
	OrderStatusInProduction        = "in_production"
	OrderStatusReadyToShip         = "ready_to_ship"
	OrderStatusShipped             = "shipped"
	OrderStatusDelivered           = "delivered"
	OrderStatusCompleted           = "completed"
	OrderStatusCancelled           = "cancelled"
	OrderStatusReturned            = "returned"
	OrderStatusRefunded            = "refunded"
)

const (
	DeliveryStatusNotReady         = "not_ready"
	DeliveryStatusReadyForShipment = "ready_for_shipment"
	DeliveryStatusShipped          = "shipped"
	DeliveryStatusDelivered        = "delivered"
	DeliveryStatusDeliveryFailed   = "delivery_failed"
	DeliveryStatusReturned         = "returned"
)

const (
	DeliveryZoneInsideDhaka  = "inside_dhaka"
	DeliveryZoneOutsideDhaka = "outside_dhaka"

	InsideDhakaDeliveryCharge  = 80
	OutsideDhakaDeliveryCharge = 130
)

const PaymentMethodCOD = "cod"

// --- Allowed Status Transition Maps ---

var allowedOrderStatusTransitions = map[string]map[string]bool{
	OrderStatusPendingConfirmation: {OrderStatusConfirmed: true, OrderStatusCancelled: true},
	OrderStatusConfirmed:           {OrderStatusProcessing: true, OrderStatusProductionPending: true, OrderStatusCancelled: true},
	OrderStatusProcessing:          {OrderStatusReadyToShip: true, OrderStatusCancelled: true},
	OrderStatusProductionPending:   {OrderStatusInProduction: true, OrderStatusCancelled: true},
	OrderStatusInProduction:        {OrderStatusReadyToShip: true, OrderStatusCancelled: true},
	OrderStatusReadyToShip:         {OrderStatusShipped: true, OrderStatusCancelled: true},
	OrderStatusShipped:             {OrderStatusDelivered: true, OrderStatusReturned: true, OrderStatusCancelled: true},
	OrderStatusDelivered:           {OrderStatusCompleted: true, OrderStatusReturned: true},
	OrderStatusCompleted:           {},
	OrderStatusCancelled:           {},
	OrderStatusReturned:            {OrderStatusRefunded: true},
	OrderStatusRefunded:            {},
}

var allowedPaymentStatusTransitions = map[string]map[string]bool{
	PaymentStatusUnpaid: {
		PaymentStatusPendingVerification: true,
		PaymentStatusAdvancePaid:         true,
		PaymentStatusPaid:                true,
		PaymentStatusCODPending:          true,
		PaymentStatusRejected:            true,
	},
	PaymentStatusPendingVerification: {
		PaymentStatusAdvancePaid:   true,
		PaymentStatusPartiallyPaid: true,
		PaymentStatusPaid:          true,
		PaymentStatusRejected:      true,
	},
	PaymentStatusAdvancePaid: {
		PaymentStatusPaid:             true,
		PaymentStatusPartiallyPaid:    true,
		PaymentStatusCODPending:       true,
		PaymentStatusCODPayoutPending: true,
		PaymentStatusRefunded:         true,
	},
	PaymentStatusPartiallyPaid: {
		PaymentStatusPaid:             true,
		PaymentStatusCODPending:       true,
		PaymentStatusCODPayoutPending: true,
		PaymentStatusRefunded:         true,
	},
	PaymentStatusPaid: {
		PaymentStatusRefunded: true,
	},
	PaymentStatusCODPending: {
		PaymentStatusCODCollected:     true,
		PaymentStatusCODPayoutPending: true,
		PaymentStatusRejected:         true,
	},
	PaymentStatusCODCollected: {
		PaymentStatusCODPayoutPending: true,
	},
	PaymentStatusCODPayoutPending: {
		PaymentStatusCODReceived: true,
	},
	PaymentStatusCODReceived: {},
	PaymentStatusRejected: {
		PaymentStatusPendingVerification: true,
	},
	PaymentStatusRefunded: {},
}

func CanTransitionOrder(from, to string) bool {
	targets, ok := allowedOrderStatusTransitions[from]
	if !ok {
		return false
	}
	return targets[to]
}

func CanTransitionPayment(from, to string) bool {
	targets, ok := allowedPaymentStatusTransitions[from]
	if !ok {
		return false
	}
	return targets[to]
}

// --- GORM Models ---

type Customer struct {
	ID                   string    `gorm:"type:uuid;primaryKey" json:"id"`
	Name                 string    `gorm:"type:text" json:"name,omitempty"`
	PhoneRaw             string    `gorm:"type:text;not null" json:"phone_raw"`
	PhoneNormalized      string    `gorm:"type:text;uniqueIndex;not null" json:"phone_normalized"`
	Email                string    `gorm:"type:text" json:"email,omitempty"`
	DefaultDistrict      string    `gorm:"type:text" json:"default_district,omitempty"`
	DefaultArea          string    `gorm:"type:text" json:"default_area,omitempty"`
	DefaultAddress       string    `gorm:"type:text" json:"default_address,omitempty"`
	FailedDeliveryCount  int       `gorm:"not null;default:0" json:"failed_delivery_count"`
	SuccessfulOrderCount int       `gorm:"not null;default:0" json:"successful_order_count"`
	Notes                string    `gorm:"type:text" json:"notes,omitempty"`
	CreatedAt            time.Time `json:"created_at"`
	UpdatedAt            time.Time `json:"updated_at"`
}

func (Customer) TableName() string { return "customers" }

func (c *Customer) BeforeCreate(tx *gorm.DB) error {
	if c.ID == "" {
		id, err := uuid.NewV7()
		if err != nil {
			return err
		}
		c.ID = id.String()
	}
	return nil
}

type Order struct {
	ID                      string      `gorm:"type:uuid;primaryKey" json:"id"`
	OrderNumber             string      `gorm:"type:text;uniqueIndex;not null" json:"order_number"`
	CustomerID              *string     `gorm:"type:uuid" json:"customer_id,omitempty"`
	CustomerName            string      `gorm:"type:text;not null" json:"customer_name"`
	CustomerPhoneRaw        string      `gorm:"type:text;not null" json:"customer_phone_raw"`
	CustomerPhoneNormalized string      `gorm:"type:text;not null" json:"customer_phone_normalized"`
	CustomerEmail           string      `gorm:"type:text" json:"customer_email,omitempty"`
	DeliveryAddress         string      `gorm:"type:text;not null" json:"delivery_address"`
	District                string      `gorm:"type:text" json:"district,omitempty"`
	Area                    string      `gorm:"type:text" json:"area,omitempty"`
	DeliveryZone            string      `gorm:"type:text;not null" json:"delivery_zone"`
	SourcePlatform          string      `gorm:"type:text" json:"source_platform,omitempty"`
	SourceRef               string      `gorm:"type:text" json:"source_ref,omitempty"`
	UtmSource               string      `gorm:"type:text" json:"utm_source,omitempty"`
	UtmMedium               string      `gorm:"type:text" json:"utm_medium,omitempty"`
	UtmCampaign             string      `gorm:"type:text" json:"utm_campaign,omitempty"`
	OrderType               string      `gorm:"type:text;not null" json:"order_type"`
	Subtotal                int         `gorm:"not null" json:"subtotal"`
	DeliveryCharge          int         `gorm:"not null;default:0" json:"delivery_charge"`
	Discount                int         `gorm:"not null;default:0" json:"discount"`
	Total                   int         `gorm:"not null" json:"total"`
	AdvanceRequired         int         `gorm:"not null;default:0" json:"advance_required"`
	AmountDue               int         `gorm:"not null;default:0" json:"amount_due"`
	PaymentPlan             string      `gorm:"type:text;not null" json:"payment_plan"`
	PrimaryPaymentMethod    string      `gorm:"type:text" json:"primary_payment_method,omitempty"`
	RemainingPaymentMethod  string      `gorm:"type:text" json:"remaining_payment_method,omitempty"`
	PaymentStatus           string      `gorm:"type:text;not null;default:unpaid" json:"payment_status"`
	OrderStatus             string      `gorm:"type:text;not null;default:pending_confirmation" json:"order_status"`
	DeliveryStatus          string      `gorm:"type:text;not null;default:not_ready" json:"delivery_status"`
	NotesCustomer           string      `gorm:"type:text" json:"notes_customer,omitempty"`
	NotesAdmin              string      `gorm:"type:text" json:"notes_admin,omitempty"`
	ConfirmedAt             *time.Time  `json:"confirmed_at,omitempty"`
	CancelledAt             *time.Time  `json:"cancelled_at,omitempty"`
	CompletedAt             *time.Time  `json:"completed_at,omitempty"`
	CreatedAt               time.Time   `json:"created_at"`
	UpdatedAt               time.Time   `json:"updated_at"`
	Customer                *Customer   `gorm:"foreignKey:CustomerID" json:"customer,omitempty"`
	Items                   []OrderItem `gorm:"foreignKey:OrderID" json:"items,omitempty"`
}

func (Order) TableName() string { return "orders" }

func (o *Order) BeforeCreate(tx *gorm.DB) error {
	if o.ID == "" {
		id, err := uuid.NewV7()
		if err != nil {
			return err
		}
		o.ID = id.String()
	}
	if o.PaymentStatus == "" {
		o.PaymentStatus = PaymentStatusUnpaid
	}
	if o.OrderStatus == "" {
		o.OrderStatus = OrderStatusPendingConfirmation
	}
	if o.DeliveryStatus == "" {
		o.DeliveryStatus = DeliveryStatusNotReady
	}
	return nil
}

type OrderItem struct {
	ID                   string    `gorm:"type:uuid;primaryKey" json:"id"`
	OrderID              string    `gorm:"type:uuid;not null" json:"order_id"`
	ProductID            *string   `gorm:"type:uuid" json:"product_id,omitempty"`
	VariantID            *string   `gorm:"type:uuid" json:"variant_id,omitempty"`
	DropID               *string   `gorm:"type:uuid" json:"drop_id,omitempty"`
	ProductNameSnapshot  string    `gorm:"type:text;not null" json:"product_name_snapshot"`
	VariantLabelSnapshot string    `gorm:"type:text" json:"variant_label_snapshot,omitempty"`
	TshirtTypeSnapshot   string    `gorm:"type:text" json:"tshirt_type_snapshot,omitempty"`
	SizeSnapshot         string    `gorm:"type:text" json:"size_snapshot,omitempty"`
	ColorSnapshot        string    `gorm:"type:text" json:"color_snapshot,omitempty"`
	UnitPrice            int       `gorm:"not null" json:"unit_price"`
	Quantity             int       `gorm:"not null" json:"quantity"`
	LineTotal            int       `gorm:"not null" json:"line_total"`
	FulfillmentType      string    `gorm:"type:text;not null" json:"fulfillment_type"`
	CreatedAt            time.Time `json:"created_at"`
}

func (OrderItem) TableName() string { return "order_items" }

func (oi *OrderItem) BeforeCreate(tx *gorm.DB) error {
	if oi.ID == "" {
		id, err := uuid.NewV7()
		if err != nil {
			return err
		}
		oi.ID = id.String()
	}
	return nil
}

// --- Cross-Module DTO Interfaces ---

type CatalogProductInfo struct {
	ID        string
	Name      string
	BasePrice int
	Status    string
}

type CatalogVariantInfo struct {
	ID             string
	ProductID      string
	Size           string
	ColorName      string
	TShirtType     string
	PriceOverride  *int
	Active         bool
	AvailableStock int
}

type DropInfo struct {
	ID            string
	Code          string
	Status        string
	PaymentRule   string
	AdvanceAmount *int
}

type CatalogReader interface {
	GetProduct(ctx context.Context, productID string) (*CatalogProductInfo, error)
	GetVariant(ctx context.Context, variantID string) (*CatalogVariantInfo, error)
	ReserveStock(ctx context.Context, variantID string, quantity int) error
	ReleaseStock(ctx context.Context, variantID string, quantity int) error
}

type DropReader interface {
	GetDrop(ctx context.Context, dropID string) (*DropInfo, error)
}

// --- Request DTOs ---

type CreateOrderItemRequest struct {
	ProductID string `json:"product_id" binding:"required"`
	VariantID string `json:"variant_id" binding:"required"`
	DropID    string `json:"drop_id"`
	Quantity  int    `json:"quantity" binding:"required,min=1"`
}

type CreateOrderRequest struct {
	CustomerName           string                   `json:"customer_name" binding:"required"`
	CustomerPhoneRaw       string                   `json:"customer_phone_raw" binding:"required"`
	CustomerEmail          string                   `json:"customer_email"`
	DeliveryAddress        string                   `json:"delivery_address" binding:"required"`
	District               string                   `json:"district"`
	Area                   string                   `json:"area"`
	DeliveryZone           string                   `json:"delivery_zone" binding:"required"`
	SourcePlatform         string                   `json:"source_platform"`
	SourceRef              string                   `json:"source_ref"`
	UtmSource              string                   `json:"utm_source"`
	UtmMedium              string                   `json:"utm_medium"`
	UtmCampaign            string                   `json:"utm_campaign"`
	OrderType              string                   `json:"order_type" binding:"required"`
	DeliveryCharge         int                      `json:"delivery_charge"`
	Discount               int                      `json:"discount"`
	PaymentPlan            string                   `json:"payment_plan" binding:"required"`
	PrimaryPaymentMethod   string                   `json:"primary_payment_method"`
	RemainingPaymentMethod string                   `json:"remaining_payment_method"`
	NotesCustomer          string                   `json:"notes_customer"`
	NotesAdmin             string                   `json:"notes_admin"`
	Items                  []CreateOrderItemRequest `json:"items" binding:"required,min=1"`
}

type UpdateOrderRequest struct {
	CustomerName           *string `json:"customer_name"`
	CustomerPhoneRaw       *string `json:"customer_phone_raw"`
	CustomerEmail          *string `json:"customer_email"`
	DeliveryAddress        *string `json:"delivery_address"`
	District               *string `json:"district"`
	Area                   *string `json:"area"`
	DeliveryZone           *string `json:"delivery_zone"`
	DeliveryCharge         *int    `json:"delivery_charge"`
	Discount               *int    `json:"discount"`
	PaymentPlan            *string `json:"payment_plan"`
	PrimaryPaymentMethod   *string `json:"primary_payment_method"`
	RemainingPaymentMethod *string `json:"remaining_payment_method"`
	NotesCustomer          *string `json:"notes_customer"`
	NotesAdmin             *string `json:"notes_admin"`
}

type UpdateOrderStatusRequest struct {
	Status string `json:"status" binding:"required"`
}

type UpdatePaymentStatusRequest struct {
	Status string `json:"status" binding:"required"`
}

type ReadyStockCheckoutItemRequest struct {
	VariantID string `json:"variant_id" binding:"required"`
	Quantity  int    `json:"quantity" binding:"required,min=1"`
}

type CreateReadyStockCheckoutRequest struct {
	CustomerName     string                          `json:"customer_name" binding:"required"`
	CustomerPhoneRaw string                          `json:"customer_phone_raw" binding:"required"`
	CustomerEmail    string                          `json:"customer_email"`
	DeliveryAddress  string                          `json:"delivery_address" binding:"required"`
	District         string                          `json:"district" binding:"required"`
	Area             string                          `json:"area"`
	DeliveryZone     string                          `json:"delivery_zone" binding:"required"`
	SourcePlatform   string                          `json:"source_platform"`
	SourceRef        string                          `json:"source_ref"`
	UtmSource        string                          `json:"utm_source"`
	UtmMedium        string                          `json:"utm_medium"`
	UtmCampaign      string                          `json:"utm_campaign"`
	NotesCustomer    string                          `json:"notes_customer"`
	Items            []ReadyStockCheckoutItemRequest `json:"items" binding:"required,min=1"`
}

type PublicOrderLookupRequest struct {
	OrderNumber      string `json:"order_number" binding:"required"`
	CustomerPhoneRaw string `json:"customer_phone_raw" binding:"required"`
}

type OrderFilter struct {
	OrderStatus   string
	PaymentStatus string
	OrderType     string
	Search        string
	Page          int
	Limit         int
}

// --- Response DTOs ---

type CustomerResponse struct {
	ID                   string    `json:"id"`
	Name                 string    `json:"name"`
	PhoneNormalized      string    `json:"phone_normalized"`
	Email                string    `json:"email"`
	DefaultDistrict      string    `json:"default_district"`
	DefaultArea          string    `json:"default_area"`
	DefaultAddress       string    `json:"default_address"`
	FailedDeliveryCount  int       `json:"failed_delivery_count"`
	SuccessfulOrderCount int       `json:"successful_order_count"`
	Notes                string    `json:"notes"`
	CreatedAt            time.Time `json:"created_at"`
}

type OrderItemResponse struct {
	ID                   string  `json:"id"`
	ProductID            *string `json:"product_id,omitempty"`
	VariantID            *string `json:"variant_id,omitempty"`
	DropID               *string `json:"drop_id,omitempty"`
	ProductNameSnapshot  string  `json:"product_name_snapshot"`
	VariantLabelSnapshot string  `json:"variant_label_snapshot,omitempty"`
	TshirtTypeSnapshot   string  `json:"tshirt_type_snapshot,omitempty"`
	SizeSnapshot         string  `json:"size_snapshot,omitempty"`
	ColorSnapshot        string  `json:"color_snapshot,omitempty"`
	UnitPrice            int     `json:"unit_price"`
	Quantity             int     `json:"quantity"`
	LineTotal            int     `json:"line_total"`
	FulfillmentType      string  `json:"fulfillment_type"`
}

type OrderResponse struct {
	ID                      string              `json:"id"`
	OrderNumber             string              `json:"order_number"`
	CustomerID              *string             `json:"customer_id,omitempty"`
	CustomerName            string              `json:"customer_name"`
	CustomerPhoneRaw        string              `json:"customer_phone_raw"`
	CustomerPhoneNormalized string              `json:"customer_phone_normalized"`
	CustomerEmail           string              `json:"customer_email,omitempty"`
	DeliveryAddress         string              `json:"delivery_address"`
	District                string              `json:"district,omitempty"`
	Area                    string              `json:"area,omitempty"`
	DeliveryZone            string              `json:"delivery_zone"`
	SourcePlatform          string              `json:"source_platform,omitempty"`
	SourceRef               string              `json:"source_ref,omitempty"`
	UtmSource               string              `json:"utm_source,omitempty"`
	UtmMedium               string              `json:"utm_medium,omitempty"`
	UtmCampaign             string              `json:"utm_campaign,omitempty"`
	OrderType               string              `json:"order_type"`
	Subtotal                int                 `json:"subtotal"`
	DeliveryCharge          int                 `json:"delivery_charge"`
	Discount                int                 `json:"discount"`
	Total                   int                 `json:"total"`
	AdvanceRequired         int                 `json:"advance_required"`
	AmountDue               int                 `json:"amount_due"`
	PaymentPlan             string              `json:"payment_plan"`
	PrimaryPaymentMethod    string              `json:"primary_payment_method,omitempty"`
	RemainingPaymentMethod  string              `json:"remaining_payment_method,omitempty"`
	PaymentStatus           string              `json:"payment_status"`
	OrderStatus             string              `json:"order_status"`
	DeliveryStatus          string              `json:"delivery_status"`
	NotesCustomer           string              `json:"notes_customer,omitempty"`
	NotesAdmin              string              `json:"notes_admin,omitempty"`
	ConfirmedAt             *time.Time          `json:"confirmed_at,omitempty"`
	CancelledAt             *time.Time          `json:"cancelled_at,omitempty"`
	CompletedAt             *time.Time          `json:"completed_at,omitempty"`
	CreatedAt               time.Time           `json:"created_at"`
	UpdatedAt               time.Time           `json:"updated_at"`
	Customer                *CustomerResponse   `json:"customer,omitempty"`
	Items                   []OrderItemResponse `json:"items,omitempty"`
}

type OrderListResponse struct {
	Total int64           `json:"total"`
	Page  int             `json:"page"`
	Limit int             `json:"limit"`
	Data  []OrderResponse `json:"data"`
}

type CustomerOrderItemResponse struct {
	ProductName  string `json:"product_name"`
	VariantLabel string `json:"variant_label,omitempty"`
	TShirtType   string `json:"tshirt_type,omitempty"`
	Size         string `json:"size,omitempty"`
	Color        string `json:"color,omitempty"`
	UnitPrice    int    `json:"unit_price"`
	Quantity     int    `json:"quantity"`
	LineTotal    int    `json:"line_total"`
}

type ReadyStockCheckoutConfirmationResponse struct {
	OrderNumber     string                      `json:"order_number"`
	OrderStatus     string                      `json:"order_status"`
	PaymentStatus   string                      `json:"payment_status"`
	DeliveryStatus  string                      `json:"delivery_status"`
	Total           int                         `json:"total"`
	AmountDue       int                         `json:"amount_due"`
	CustomerPhone   string                      `json:"customer_phone"`
	DeliveryAddress string                      `json:"delivery_address"`
	District        string                      `json:"district"`
	Area            string                      `json:"area,omitempty"`
	DeliveryZone    string                      `json:"delivery_zone"`
	DeliveryCharge  int                         `json:"delivery_charge"`
	Items           []CustomerOrderItemResponse `json:"items"`
	Message         string                      `json:"message"`
}

type PublicOrderLookupResponse struct {
	OrderNumber     string                      `json:"order_number"`
	OrderStatus     string                      `json:"order_status"`
	PaymentStatus   string                      `json:"payment_status"`
	DeliveryStatus  string                      `json:"delivery_status"`
	Total           int                         `json:"total"`
	AmountDue       int                         `json:"amount_due"`
	CustomerName    string                      `json:"customer_name"`
	CustomerPhone   string                      `json:"customer_phone"`
	DeliveryAddress string                      `json:"-"`
	District        string                      `json:"district"`
	Area            string                      `json:"area,omitempty"`
	DeliveryZone    string                      `json:"delivery_zone"`
	DeliveryCharge  int                         `json:"delivery_charge"`
	Items           []CustomerOrderItemResponse `json:"items"`
}

// --- Conversion Helpers ---

func ToCustomerResponse(c *Customer) *CustomerResponse {
	if c == nil {
		return nil
	}
	return &CustomerResponse{
		ID:                   c.ID,
		Name:                 c.Name,
		PhoneNormalized:      c.PhoneNormalized,
		Email:                c.Email,
		DefaultDistrict:      c.DefaultDistrict,
		DefaultArea:          c.DefaultArea,
		DefaultAddress:       c.DefaultAddress,
		FailedDeliveryCount:  c.FailedDeliveryCount,
		SuccessfulOrderCount: c.SuccessfulOrderCount,
		Notes:                c.Notes,
		CreatedAt:            c.CreatedAt,
	}
}

func ToOrderItemResponse(oi OrderItem) OrderItemResponse {
	return OrderItemResponse{
		ID:                   oi.ID,
		ProductID:            oi.ProductID,
		VariantID:            oi.VariantID,
		DropID:               oi.DropID,
		ProductNameSnapshot:  oi.ProductNameSnapshot,
		VariantLabelSnapshot: oi.VariantLabelSnapshot,
		TshirtTypeSnapshot:   oi.TshirtTypeSnapshot,
		SizeSnapshot:         oi.SizeSnapshot,
		ColorSnapshot:        oi.ColorSnapshot,
		UnitPrice:            oi.UnitPrice,
		Quantity:             oi.Quantity,
		LineTotal:            oi.LineTotal,
		FulfillmentType:      oi.FulfillmentType,
	}
}

func ToCustomerOrderItemResponse(oi OrderItem) CustomerOrderItemResponse {
	return CustomerOrderItemResponse{
		ProductName:  oi.ProductNameSnapshot,
		VariantLabel: oi.VariantLabelSnapshot,
		TShirtType:   oi.TshirtTypeSnapshot,
		Size:         oi.SizeSnapshot,
		Color:        oi.ColorSnapshot,
		UnitPrice:    oi.UnitPrice,
		Quantity:     oi.Quantity,
		LineTotal:    oi.LineTotal,
	}
}

func customerOrderItems(o *Order) []CustomerOrderItemResponse {
	items := make([]CustomerOrderItemResponse, 0, len(o.Items))
	for _, item := range o.Items {
		items = append(items, ToCustomerOrderItemResponse(item))
	}
	return items
}

func ToReadyStockCheckoutConfirmationResponse(o *Order) ReadyStockCheckoutConfirmationResponse {
	return ReadyStockCheckoutConfirmationResponse{
		OrderNumber:     o.OrderNumber,
		OrderStatus:     o.OrderStatus,
		PaymentStatus:   o.PaymentStatus,
		DeliveryStatus:  o.DeliveryStatus,
		Total:           o.Total,
		AmountDue:       o.AmountDue,
		CustomerPhone:   o.CustomerPhoneNormalized,
		DeliveryAddress: o.DeliveryAddress,
		District:        o.District,
		Area:            o.Area,
		DeliveryZone:    o.DeliveryZone,
		DeliveryCharge:  o.DeliveryCharge,
		Items:           customerOrderItems(o),
		Message:         "Order submitted and pending confirmation.",
	}
}

func ToPublicOrderLookupResponse(o *Order) PublicOrderLookupResponse {
	return PublicOrderLookupResponse{
		OrderNumber:    o.OrderNumber,
		OrderStatus:    o.OrderStatus,
		PaymentStatus:  o.PaymentStatus,
		DeliveryStatus: o.DeliveryStatus,
		Total:          o.Total,
		AmountDue:      o.AmountDue,
		CustomerName:   o.CustomerName,
		CustomerPhone:  maskPhone(o.CustomerPhoneNormalized),
		District:       o.District,
		Area:           o.Area,
		DeliveryZone:   o.DeliveryZone,
		DeliveryCharge: o.DeliveryCharge,
		Items:          customerOrderItems(o),
	}
}

func maskPhone(phone string) string {
	if len(phone) < 5 {
		return phone
	}
	return phone[:4] + "*******" + phone[len(phone)-2:]
}

func ToOrderResponse(o *Order) OrderResponse {
	resp := OrderResponse{
		ID:                      o.ID,
		OrderNumber:             o.OrderNumber,
		CustomerID:              o.CustomerID,
		CustomerName:            o.CustomerName,
		CustomerPhoneRaw:        o.CustomerPhoneRaw,
		CustomerPhoneNormalized: o.CustomerPhoneNormalized,
		CustomerEmail:           o.CustomerEmail,
		DeliveryAddress:         o.DeliveryAddress,
		District:                o.District,
		Area:                    o.Area,
		DeliveryZone:            o.DeliveryZone,
		SourcePlatform:          o.SourcePlatform,
		SourceRef:               o.SourceRef,
		UtmSource:               o.UtmSource,
		UtmMedium:               o.UtmMedium,
		UtmCampaign:             o.UtmCampaign,
		OrderType:               o.OrderType,
		Subtotal:                o.Subtotal,
		DeliveryCharge:          o.DeliveryCharge,
		Discount:                o.Discount,
		Total:                   o.Total,
		AdvanceRequired:         o.AdvanceRequired,
		AmountDue:               o.AmountDue,
		PaymentPlan:             o.PaymentPlan,
		PrimaryPaymentMethod:    o.PrimaryPaymentMethod,
		RemainingPaymentMethod:  o.RemainingPaymentMethod,
		PaymentStatus:           o.PaymentStatus,
		OrderStatus:             o.OrderStatus,
		DeliveryStatus:          o.DeliveryStatus,
		NotesCustomer:           o.NotesCustomer,
		NotesAdmin:              o.NotesAdmin,
		ConfirmedAt:             o.ConfirmedAt,
		CancelledAt:             o.CancelledAt,
		CompletedAt:             o.CompletedAt,
		CreatedAt:               o.CreatedAt,
		UpdatedAt:               o.UpdatedAt,
	}
	if o.Customer != nil {
		resp.Customer = ToCustomerResponse(o.Customer)
	}
	for _, item := range o.Items {
		resp.Items = append(resp.Items, ToOrderItemResponse(item))
	}
	return resp
}
