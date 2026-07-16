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
	PaymentStatusPartiallyRefunded   = "partially_refunded"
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
	OrderStatusPartiallyReturned   = "partially_returned"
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

	InsideDhakaDeliveryCharge  = 8000
	OutsideDhakaDeliveryCharge = 13000
)

const (
	PaymentMethodCOD         = "cod"
	PaymentMethodManualBKash = "bkash_manual"
	PaymentMethodManualNagad = "nagad_manual"
)

const (
	CouponTypePercentage   = "percentage"
	CouponTypeFixed        = "fixed"
	CouponTypeFreeShipping = "free_shipping"
)

const (
	PaymentAttemptSubmitted      = "submitted"
	PaymentAttemptVerified       = "verified"
	PaymentAttemptRejected       = "rejected"
	PaymentAttemptAmountMismatch = "amount_mismatch"
	PaymentAttemptExpired        = "expired"
	PaymentAttemptCancelled      = "cancelled"
)

// Canonical rejection-reason codes for a manual payment attempt. Free-text
// rejection is no longer accepted; admins pick one of these codes and may add
// an optional note. Persisted in payment_attempts.rejection_reason.
const (
	PaymentRejectionReasonWrongAmount         = "wrong_amount"
	PaymentRejectionReasonTransactionNotFound = "transaction_not_found"
	PaymentRejectionReasonSenderPhoneMismatch = "sender_phone_mismatch"
	PaymentRejectionReasonDuplicatePayment    = "duplicate_payment"
	PaymentRejectionReasonSuspectedFraud      = "suspected_fraud"
	PaymentRejectionReasonExpiredWindow       = "expired_window"
	PaymentRejectionReasonOther               = "other"

	// PaymentRejectionReasonMaxLength bounds the optional human note stored
	// alongside the rejection code (payment_attempts.rejection_note).
	PaymentRejectionNoteMaxLength = 500
)

// ValidPaymentRejectionReason reports whether reason is one of the canonical
// rejection codes. Used by the service layer to validate admin input before
// persisting a rejection.
func ValidPaymentRejectionReason(reason string) bool {
	switch reason {
	case PaymentRejectionReasonWrongAmount,
		PaymentRejectionReasonTransactionNotFound,
		PaymentRejectionReasonSenderPhoneMismatch,
		PaymentRejectionReasonDuplicatePayment,
		PaymentRejectionReasonSuspectedFraud,
		PaymentRejectionReasonExpiredWindow,
		PaymentRejectionReasonOther:
		return true
	}
	return false
}

// --- Allowed Status Transition Maps ---

var allowedOrderStatusTransitions = map[string]map[string]bool{
	OrderStatusPendingConfirmation: {OrderStatusConfirmed: true, OrderStatusCancelled: true},
	OrderStatusConfirmed:           {OrderStatusProcessing: true, OrderStatusProductionPending: true, OrderStatusCancelled: true},
	OrderStatusProcessing:          {OrderStatusReadyToShip: true, OrderStatusCancelled: true},
	OrderStatusProductionPending:   {OrderStatusInProduction: true, OrderStatusCancelled: true},
	OrderStatusInProduction:        {OrderStatusReadyToShip: true, OrderStatusCancelled: true},
	OrderStatusReadyToShip:         {OrderStatusShipped: true, OrderStatusCancelled: true},
	OrderStatusShipped:             {OrderStatusDelivered: true, OrderStatusReturned: true},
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

// --- Cross-Module DTO Interfaces ---

type CatalogProductInfo struct {
	ID        string
	Name      string
	BasePrice int
	Status    string
}

type CatalogVariantInfo struct {
	ID                  string
	ProductID           string
	SKU                 string
	CombinationLabel    string
	Size                string
	ColorName           string
	TShirtType          string
	PriceOverride       *int
	SalePrice           *int
	Active              bool
	AvailableStock      int
	ShippingWeightGrams *int
}

type DropInfo struct {
	ID                       string
	Code                     string
	Name                     string
	Slug                     string
	Status                   string
	PaymentRule              string
	AdvanceAmount            *int
	StartsAt                 *time.Time
	ClosesAt                 *time.Time
	EstimatedProductionStart *time.Time
	EstimatedDeliveryStart   *time.Time
	EstimatedDeliveryEnd     *time.Time
	CorrectionWindowMinutes  int
}

type PreorderVariantInfo struct {
	TermVariantID   string
	DropID          string
	ProductID       string
	VariantID       string
	PreorderPrice   int
	RequiredAdvance int
}

type CatalogReader interface {
	GetProduct(ctx context.Context, productID string) (*CatalogProductInfo, error)
	GetVariant(ctx context.Context, variantID string) (*CatalogVariantInfo, error)
	GetSellableVariant(ctx context.Context, variantID string) (*CatalogVariantInfo, error)
}

type DropReader interface {
	GetDrop(ctx context.Context, dropID string) (*DropInfo, error)
	GetDropForCheckout(ctx context.Context, dropID string) (*DropInfo, error)
	GetPreorderVariant(ctx context.Context, dropID, variantID string) (*PreorderVariantInfo, error)
}

// CustomerInfo is the cross-module DTO for customer data needed by orders.
type CustomerInfo struct {
	ID              string
	Name            string
	PhoneRaw        string
	PhoneNormalized string
	Email           string
	DefaultDistrict string
	DefaultArea     string
	DefaultAddress  string
}

// CustomerReader provides cross-module access to customer data.
type CustomerReader interface {
	GetCustomer(ctx context.Context, customerID string) (*CustomerInfo, error)
	GetOrCreateByPhone(ctx context.Context, phoneRaw string, name string) (*CustomerInfo, error)
}

// --- GORM Models ---

type Order struct {
	ID                      string      `gorm:"type:uuid;primaryKey" json:"id"`
	OrderNumber             string      `gorm:"type:text;uniqueIndex;not null" json:"order_number"`
	CustomerID              *string     `gorm:"type:uuid" json:"customer_id,omitempty"`
	CustomerName            string      `gorm:"type:text;not null" json:"customer_name"`
	CustomerPhoneRaw        string      `gorm:"type:text;not null" json:"customer_phone_raw"`
	CustomerPhoneNormalized string      `gorm:"type:text;not null" json:"customer_phone_normalized"`
	CustomerEmail           string      `gorm:"type:text" json:"customer_email,omitempty"`
	BillingName             string      `gorm:"type:text" json:"billing_name,omitempty"`
	BillingAddress          string      `gorm:"type:text" json:"billing_address,omitempty"`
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
	CouponID                *string     `gorm:"type:uuid" json:"coupon_id,omitempty"`
	CouponCode              string      `gorm:"type:text" json:"coupon_code,omitempty"`
	CouponType              string      `gorm:"type:text" json:"coupon_type,omitempty"`
	CouponDiscount          int         `gorm:"not null;default:0" json:"coupon_discount"`
	CouponShippingDiscount  int         `gorm:"not null;default:0" json:"coupon_shipping_discount"`
	SubstitutionAdjustment  int         `gorm:"not null;default:0" json:"substitution_adjustment"`
	RoundingAdjustment      int         `gorm:"not null;default:0" json:"rounding_adjustment"`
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
	ID                      string    `gorm:"type:uuid;primaryKey" json:"id"`
	OrderID                 string    `gorm:"type:uuid;not null" json:"order_id"`
	ProductID               *string   `gorm:"type:uuid" json:"product_id,omitempty"`
	VariantID               *string   `gorm:"type:uuid" json:"variant_id,omitempty"`
	DropID                  *string   `gorm:"type:uuid" json:"drop_id,omitempty"`
	DropTermVariantID       *string   `gorm:"type:uuid" json:"drop_term_variant_id,omitempty"`
	ProductNameSnapshot     string    `gorm:"type:text;not null" json:"product_name_snapshot"`
	VariantLabelSnapshot    string    `gorm:"type:text" json:"variant_label_snapshot,omitempty"`
	TshirtTypeSnapshot      string    `gorm:"type:text" json:"tshirt_type_snapshot,omitempty"`
	SizeSnapshot            string    `gorm:"type:text" json:"size_snapshot,omitempty"`
	ColorSnapshot           string    `gorm:"type:text" json:"color_snapshot,omitempty"`
	UnitPrice               int       `gorm:"not null" json:"unit_price"`
	Quantity                int       `gorm:"not null" json:"quantity"`
	LineTotal               int       `gorm:"not null" json:"line_total"`
	RequiredAdvanceSnapshot int       `gorm:"not null;default:0" json:"required_advance_snapshot"`
	CancelledQuantity       int       `gorm:"not null;default:0" json:"cancelled_quantity"`
	AllocatedQuantity       int       `gorm:"not null;default:0" json:"allocated_quantity"`
	FulfillmentType         string    `gorm:"type:text;not null" json:"fulfillment_type"`
	UnitShippingWeightGrams *int      `json:"unit_shipping_weight_grams,omitempty"`
	CreatedAt               time.Time `json:"created_at"`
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

type Coupon struct {
	ID                     string     `gorm:"type:uuid;primaryKey" json:"id"`
	Code                   string     `gorm:"type:text;uniqueIndex;not null" json:"code"`
	DiscountType           string     `gorm:"type:text;not null" json:"discount_type"`
	Value                  int        `json:"value"`
	MaxDiscount            *int       `json:"max_discount,omitempty"`
	MinimumSubtotal        int        `json:"minimum_subtotal"`
	StartsAt               *time.Time `json:"starts_at,omitempty"`
	EndsAt                 *time.Time `json:"ends_at,omitempty"`
	UsageLimit             *int       `json:"usage_limit,omitempty"`
	PerCustomerLimit       *int       `json:"per_customer_limit,omitempty"`
	Active                 bool       `json:"active"`
	ReducesRequiredAdvance bool       `json:"reduces_required_advance"`
	EligibleOrderTypes     []string   `gorm:"-" json:"eligible_order_types"`
	DropIDs                []string   `gorm:"-" json:"drop_ids"`
	ProductIDs             []string   `gorm:"-" json:"product_ids"`
	CreatedAt              time.Time  `json:"created_at"`
	UpdatedAt              time.Time  `json:"updated_at"`
}

func (Coupon) TableName() string { return "coupons" }

type CouponRedemption struct {
	ID               string    `gorm:"type:uuid;primaryKey" json:"id"`
	CouponID         string    `gorm:"type:uuid;not null" json:"coupon_id"`
	OrderID          string    `gorm:"type:uuid;not null;uniqueIndex" json:"order_id"`
	CustomerID       string    `gorm:"type:uuid;not null" json:"customer_id"`
	Code             string    `json:"code"`
	Discount         int       `json:"discount"`
	ShippingDiscount int       `json:"shipping_discount"`
	CreatedAt        time.Time `json:"created_at"`
}

func (CouponRedemption) TableName() string { return "coupon_redemptions" }

type PaymentAttempt struct {
	ID                 string     `gorm:"type:uuid;primaryKey" json:"id"`
	OrderID            string     `gorm:"type:uuid;not null" json:"order_id"`
	CustomerID         string     `gorm:"type:uuid;not null" json:"customer_id"`
	Method             string     `json:"method"`
	Amount             int        `json:"amount"`
	Currency           string     `json:"currency"`
	SenderPhone        string     `json:"sender_phone,omitempty"`
	ExternalReference  string     `json:"external_reference,omitempty"`
	Status             string     `json:"status"`
	RejectionReason    *string    `gorm:"column:rejection_reason;type:text" json:"rejection_reason,omitempty"`
	RejectionNote      *string    `gorm:"column:rejection_note;type:text" json:"rejection_note,omitempty"`
	VerifiedPaymentID  *string    `gorm:"type:uuid" json:"verified_payment_id,omitempty"`
	ReplacesAttemptID  *string    `gorm:"type:uuid" json:"replaces_attempt_id,omitempty"`
	CorrectionDeadline *time.Time `json:"correction_deadline,omitempty"`
	IdempotencyKey     string     `json:"-"`
	RequestHash        string     `json:"-"`
	ActorType          string     `json:"actor_type"`
	ActorID            *string    `gorm:"type:uuid" json:"actor_id,omitempty"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`
}

func (PaymentAttempt) TableName() string { return "payment_attempts" }

// --- Request DTOs ---

type CreateOrderItemRequest struct {
	ProductID string `json:"product_id" binding:"required"`
	VariantID string `json:"variant_id" binding:"required"`
	DropID    string `json:"drop_id"`
	Quantity  int    `json:"quantity" binding:"required,min=1"`
}

type CreateOrderRequest struct {
	ActorID                string                   `json:"-"`
	CustomerName           string                   `json:"customer_name" binding:"required"`
	CustomerPhoneRaw       string                   `json:"customer_phone_raw" binding:"required"`
	CustomerEmail          string                   `json:"customer_email"`
	BillingName            string                   `json:"billing_name"`
	BillingAddress         string                   `json:"billing_address"`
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
	CouponCode             string                   `json:"coupon_code"`
	PaymentPlan            string                   `json:"payment_plan"`
	PrimaryPaymentMethod   string                   `json:"primary_payment_method"`
	RemainingPaymentMethod string                   `json:"remaining_payment_method"`
	NotesCustomer          string                   `json:"notes_customer"`
	NotesAdmin             string                   `json:"notes_admin"`
	Items                  []CreateOrderItemRequest `json:"items" binding:"required,min=1"`
}

// CreatePreorderCheckoutRequest is accepted only on the authenticated customer
// route. Customer identity and commercial pricing are resolved server-side.
type CreatePreorderCheckoutRequest struct {
	CustomerName         string                   `json:"customer_name"`
	CustomerEmail        string                   `json:"customer_email"`
	BillingName          string                   `json:"billing_name"`
	BillingAddress       string                   `json:"billing_address"`
	DeliveryAddress      string                   `json:"delivery_address" binding:"required"`
	District             string                   `json:"district"`
	Area                 string                   `json:"area"`
	DeliveryZone         string                   `json:"delivery_zone" binding:"required"`
	PrimaryPaymentMethod string                   `json:"primary_payment_method" binding:"required"`
	CouponCode           string                   `json:"coupon_code"`
	NotesCustomer        string                   `json:"notes_customer"`
	Items                []CreateOrderItemRequest `json:"items" binding:"required,min=1"`
}

type PreorderQuoteResponse struct {
	Items                    []OrderItemResponse `json:"items"`
	Subtotal                 int                 `json:"subtotal"`
	DeliveryCharge           int                 `json:"delivery_charge"`
	Discount                 int                 `json:"discount"`
	CouponCode               string              `json:"coupon_code,omitempty"`
	CouponType               string              `json:"coupon_type,omitempty"`
	CouponDiscount           int                 `json:"coupon_discount"`
	CouponShippingDiscount   int                 `json:"coupon_shipping_discount"`
	RoundingAdjustment       int                 `json:"rounding_adjustment"`
	Total                    int                 `json:"total"`
	RequiredAdvance          int                 `json:"required_advance"`
	AmountDueNow             int                 `json:"amount_due_now"`
	PaymentRule              string              `json:"payment_rule"`
	DropID                   string              `json:"drop_id"`
	DropCode                 string              `json:"drop_code"`
	DropName                 string              `json:"drop_name"`
	DropSlug                 string              `json:"drop_slug"`
	ClosesAt                 *time.Time          `json:"closes_at,omitempty"`
	EstimatedProductionStart *time.Time          `json:"estimated_production_start,omitempty"`
	EstimatedDeliveryStart   *time.Time          `json:"estimated_delivery_start,omitempty"`
	EstimatedDeliveryEnd     *time.Time          `json:"estimated_delivery_end,omitempty"`
	ExpiresAt                time.Time           `json:"expires_at"`
}

type UpdateOrderRequest struct {
	CustomerName           *string `json:"customer_name"`
	CustomerPhoneRaw       *string `json:"customer_phone_raw"`
	CustomerEmail          *string `json:"customer_email"`
	BillingName            *string `json:"billing_name"`
	BillingAddress         *string `json:"billing_address"`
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

type UpdatePaymentStatusRequest struct {
	Status string `json:"status" binding:"required"`
}

type ReadyStockCheckoutItemRequest struct {
	VariantID string `json:"variant_id" binding:"required"`
	Quantity  int    `json:"quantity" binding:"required,min=1"`
}

// CreateReadyStockCheckoutRequest is used for authenticated customer checkout.
// Customer identity comes from the JWT; delivery details are provided per-order.
type CreateReadyStockCheckoutRequest struct {
	CustomerName     string                          `json:"customer_name"`
	CustomerPhoneRaw string                          `json:"customer_phone_raw"`
	CustomerEmail    string                          `json:"customer_email"`
	BillingName      string                          `json:"billing_name"`
	BillingAddress   string                          `json:"billing_address"`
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
	CouponCode       string                          `json:"coupon_code"`
	Payment          *ManualPaymentAttemptRequest    `json:"payment,omitempty"`
	Items            []ReadyStockCheckoutItemRequest `json:"items" binding:"required,min=1"`
}

type ManualPaymentAttemptRequest struct {
	Method            string `json:"method"`
	Amount            int    `json:"amount"`
	SenderPhone       string `json:"sender_phone"`
	ExternalReference string `json:"external_reference"`
	ReplacesAttemptID string `json:"replaces_attempt_id,omitempty"`
}

type ReadyStockQuoteRequest struct {
	DeliveryZone string                          `json:"delivery_zone" binding:"required"`
	CouponCode   string                          `json:"coupon_code"`
	Items        []ReadyStockCheckoutItemRequest `json:"items" binding:"required,min=1"`
}

type OrderFilter struct {
	OrderStatus   string
	PaymentStatus string
	OrderType     string
	CustomerID    string
	Search        string
	Page          int
	Limit         int
}

// --- Response DTOs ---

type OrderItemResponse struct {
	ID                      string  `json:"id"`
	ProductID               *string `json:"product_id,omitempty"`
	VariantID               *string `json:"variant_id,omitempty"`
	DropID                  *string `json:"drop_id,omitempty"`
	DropTermVariantID       *string `json:"drop_term_variant_id,omitempty"`
	ProductNameSnapshot     string  `json:"product_name_snapshot"`
	VariantLabelSnapshot    string  `json:"variant_label_snapshot,omitempty"`
	TshirtTypeSnapshot      string  `json:"tshirt_type_snapshot,omitempty"`
	SizeSnapshot            string  `json:"size_snapshot,omitempty"`
	ColorSnapshot           string  `json:"color_snapshot,omitempty"`
	UnitPrice               int     `json:"unit_price"`
	Quantity                int     `json:"quantity"`
	LineTotal               int     `json:"line_total"`
	RequiredAdvanceSnapshot int     `json:"required_advance_snapshot"`
	CancelledQuantity       int     `json:"cancelled_quantity"`
	AllocatedQuantity       int     `json:"allocated_quantity"`
	FulfillmentType         string  `json:"fulfillment_type"`
	UnitShippingWeightGrams *int    `json:"unit_shipping_weight_grams,omitempty"`
}

type OrderResponse struct {
	ID                      string              `json:"id"`
	OrderNumber             string              `json:"order_number"`
	CustomerID              *string             `json:"customer_id,omitempty"`
	CustomerName            string              `json:"customer_name"`
	CustomerPhoneRaw        string              `json:"customer_phone_raw"`
	CustomerPhoneNormalized string              `json:"customer_phone_normalized"`
	CustomerEmail           string              `json:"customer_email,omitempty"`
	BillingName             string              `json:"billing_name,omitempty"`
	BillingAddress          string              `json:"billing_address,omitempty"`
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
	CouponID                *string             `json:"coupon_id,omitempty"`
	CouponCode              string              `json:"coupon_code,omitempty"`
	CouponType              string              `json:"coupon_type,omitempty"`
	CouponDiscount          int                 `json:"coupon_discount"`
	CouponShippingDiscount  int                 `json:"coupon_shipping_discount"`
	SubstitutionAdjustment  int                 `json:"substitution_adjustment"`
	RoundingAdjustment      int                 `json:"rounding_adjustment"`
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
	Items                   []OrderItemResponse `json:"items,omitempty"`
}

type OrderListResponse struct {
	Total int64           `json:"total"`
	Page  int             `json:"page"`
	Limit int             `json:"limit"`
	Data  []OrderResponse `json:"data"`
}

type CustomerOrderSummaryResponse struct {
	ID             string                      `json:"id"`
	OrderNumber    string                      `json:"order_number"`
	OrderType      string                      `json:"order_type"`
	Total          int                         `json:"total"`
	AmountDue      int                         `json:"amount_due"`
	PaymentStatus  string                      `json:"payment_status"`
	OrderStatus    string                      `json:"order_status"`
	DeliveryStatus string                      `json:"delivery_status"`
	CreatedAt      time.Time                   `json:"created_at"`
	UpdatedAt      time.Time                   `json:"updated_at"`
	Items          []CustomerOrderItemResponse `json:"items,omitempty"`
}

type CustomerOrderListResponse struct {
	Total int64                          `json:"total"`
	Page  int                            `json:"page"`
	Limit int                            `json:"limit"`
	Data  []CustomerOrderSummaryResponse `json:"data"`
}

type CustomerOrderDetailResponse struct {
	ID                     string                      `json:"id"`
	OrderNumber            string                      `json:"order_number"`
	OrderType              string                      `json:"order_type"`
	Subtotal               int                         `json:"subtotal"`
	DeliveryCharge         int                         `json:"delivery_charge"`
	Discount               int                         `json:"discount"`
	CouponCode             string                      `json:"coupon_code,omitempty"`
	CouponType             string                      `json:"coupon_type,omitempty"`
	CouponDiscount         int                         `json:"coupon_discount"`
	CouponShippingDiscount int                         `json:"coupon_shipping_discount"`
	RoundingAdjustment     int                         `json:"rounding_adjustment"`
	Total                  int                         `json:"total"`
	AdvanceRequired        int                         `json:"advance_required"`
	AmountDue              int                         `json:"amount_due"`
	PaymentPlan            string                      `json:"payment_plan"`
	PrimaryPaymentMethod   string                      `json:"primary_payment_method,omitempty"`
	RemainingPaymentMethod string                      `json:"remaining_payment_method,omitempty"`
	PaymentStatus          string                      `json:"payment_status"`
	OrderStatus            string                      `json:"order_status"`
	DeliveryStatus         string                      `json:"delivery_status"`
	DeliveryAddress        string                      `json:"delivery_address"`
	District               string                      `json:"district,omitempty"`
	Area                   string                      `json:"area,omitempty"`
	DeliveryZone           string                      `json:"delivery_zone"`
	CreatedAt              time.Time                   `json:"created_at"`
	UpdatedAt              time.Time                   `json:"updated_at"`
	Items                  []CustomerOrderItemResponse `json:"items"`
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
	OrderID                string                      `json:"order_id"`
	OrderNumber            string                      `json:"order_number"`
	OrderStatus            string                      `json:"order_status"`
	PaymentStatus          string                      `json:"payment_status"`
	DeliveryStatus         string                      `json:"delivery_status"`
	Subtotal               int                         `json:"subtotal"`
	Total                  int                         `json:"total"`
	AmountDue              int                         `json:"amount_due"`
	CustomerPhone          string                      `json:"customer_phone"`
	DeliveryAddress        string                      `json:"delivery_address"`
	District               string                      `json:"district"`
	Area                   string                      `json:"area,omitempty"`
	DeliveryZone           string                      `json:"delivery_zone"`
	DeliveryCharge         int                         `json:"delivery_charge"`
	Discount               int                         `json:"discount"`
	CouponCode             string                      `json:"coupon_code,omitempty"`
	CouponType             string                      `json:"coupon_type,omitempty"`
	CouponDiscount         int                         `json:"coupon_discount"`
	CouponShippingDiscount int                         `json:"coupon_shipping_discount"`
	Items                  []CustomerOrderItemResponse `json:"items"`
	Message                string                      `json:"message"`
}

type PaymentAttemptResponse struct {
	ID                 string     `json:"id"`
	Method             string     `json:"method"`
	Amount             int        `json:"amount"`
	OrderID            string     `json:"order_id"`
	SenderPhone        string     `json:"sender_phone,omitempty"`
	Status             string     `json:"status"`
	ExternalReference  string     `json:"external_reference,omitempty"`
	RejectionReason    string     `json:"rejection_reason,omitempty"`
	RejectionNote      string     `json:"rejection_note,omitempty"`
	ReplacesAttemptID  *string    `json:"replaces_attempt_id,omitempty"`
	CorrectionDeadline *time.Time `json:"correction_deadline,omitempty"`
	CreatedAt          time.Time  `json:"created_at"`
}

// --- Conversion Helpers ---

func ToOrderItemResponse(oi OrderItem) OrderItemResponse {
	return OrderItemResponse{
		ID:                      oi.ID,
		ProductID:               oi.ProductID,
		VariantID:               oi.VariantID,
		DropID:                  oi.DropID,
		DropTermVariantID:       oi.DropTermVariantID,
		ProductNameSnapshot:     oi.ProductNameSnapshot,
		VariantLabelSnapshot:    oi.VariantLabelSnapshot,
		TshirtTypeSnapshot:      oi.TshirtTypeSnapshot,
		SizeSnapshot:            oi.SizeSnapshot,
		ColorSnapshot:           oi.ColorSnapshot,
		UnitPrice:               oi.UnitPrice,
		Quantity:                oi.Quantity,
		LineTotal:               oi.LineTotal,
		RequiredAdvanceSnapshot: oi.RequiredAdvanceSnapshot,
		CancelledQuantity:       oi.CancelledQuantity,
		AllocatedQuantity:       oi.AllocatedQuantity,
		FulfillmentType:         oi.FulfillmentType,
		UnitShippingWeightGrams: oi.UnitShippingWeightGrams,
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

func ToCustomerOrderSummaryResponse(o *Order) CustomerOrderSummaryResponse {
	return CustomerOrderSummaryResponse{
		ID:             o.ID,
		OrderNumber:    o.OrderNumber,
		OrderType:      o.OrderType,
		Total:          o.Total,
		AmountDue:      o.AmountDue,
		PaymentStatus:  o.PaymentStatus,
		OrderStatus:    o.OrderStatus,
		DeliveryStatus: o.DeliveryStatus,
		CreatedAt:      o.CreatedAt,
		UpdatedAt:      o.UpdatedAt,
		Items:          customerOrderItems(o),
	}
}

func ToCustomerOrderDetailResponse(o *OrderResponse) CustomerOrderDetailResponse {
	items := make([]CustomerOrderItemResponse, 0, len(o.Items))
	for _, item := range o.Items {
		items = append(items, CustomerOrderItemResponse{ProductName: item.ProductNameSnapshot, VariantLabel: item.VariantLabelSnapshot, TShirtType: item.TshirtTypeSnapshot, Size: item.SizeSnapshot, Color: item.ColorSnapshot, UnitPrice: item.UnitPrice, Quantity: item.Quantity, LineTotal: item.LineTotal})
	}
	return CustomerOrderDetailResponse{
		ID: o.ID, OrderNumber: o.OrderNumber, OrderType: o.OrderType,
		Subtotal: o.Subtotal, DeliveryCharge: o.DeliveryCharge, Discount: o.Discount,
		CouponCode: o.CouponCode, CouponType: o.CouponType, CouponDiscount: o.CouponDiscount,
		CouponShippingDiscount: o.CouponShippingDiscount, RoundingAdjustment: o.RoundingAdjustment,
		Total: o.Total, AdvanceRequired: o.AdvanceRequired, AmountDue: o.AmountDue, PaymentPlan: o.PaymentPlan,
		PrimaryPaymentMethod: o.PrimaryPaymentMethod, RemainingPaymentMethod: o.RemainingPaymentMethod,
		PaymentStatus: o.PaymentStatus, OrderStatus: o.OrderStatus, DeliveryStatus: o.DeliveryStatus,
		DeliveryAddress: o.DeliveryAddress, District: o.District, Area: o.Area,
		DeliveryZone: o.DeliveryZone, CreatedAt: o.CreatedAt, UpdatedAt: o.UpdatedAt, Items: items,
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
		OrderID:                o.ID,
		OrderNumber:            o.OrderNumber,
		OrderStatus:            o.OrderStatus,
		PaymentStatus:          o.PaymentStatus,
		DeliveryStatus:         o.DeliveryStatus,
		Subtotal:               o.Subtotal,
		Total:                  o.Total,
		AmountDue:              o.AmountDue,
		CustomerPhone:          o.CustomerPhoneNormalized,
		DeliveryAddress:        o.DeliveryAddress,
		District:               o.District,
		Area:                   o.Area,
		DeliveryZone:           o.DeliveryZone,
		DeliveryCharge:         o.DeliveryCharge,
		Discount:               o.Discount,
		CouponCode:             o.CouponCode,
		CouponType:             o.CouponType,
		CouponDiscount:         o.CouponDiscount,
		CouponShippingDiscount: o.CouponShippingDiscount,
		Items:                  customerOrderItems(o),
		Message:                "Order submitted and pending confirmation.",
	}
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
		BillingName:             o.BillingName,
		BillingAddress:          o.BillingAddress,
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
		CouponID:                o.CouponID,
		CouponCode:              o.CouponCode,
		CouponType:              o.CouponType,
		CouponDiscount:          o.CouponDiscount,
		CouponShippingDiscount:  o.CouponShippingDiscount,
		SubstitutionAdjustment:  o.SubstitutionAdjustment,
		RoundingAdjustment:      o.RoundingAdjustment,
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
	for _, item := range o.Items {
		resp.Items = append(resp.Items, ToOrderItemResponse(item))
	}
	return resp
}
