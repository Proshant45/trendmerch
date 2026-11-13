package documents

import (
	"encoding/json"
	"time"
)

const (
	TypeInvoice       = "invoice"
	TypeReceipt       = "receipt"
	TypeCreditNote    = "credit_note"
	TypeRefundReceipt = "refund_receipt"

	StatusDue               = "due"
	StatusPartiallyPaid     = "partially_paid"
	StatusPaid              = "paid"
	StatusPartiallyCredited = "partially_credited"
	StatusCredited          = "credited"
	StatusIssued            = "issued"
	StatusVoid              = "void"
	StatusReversed          = "reversed"

	TemplateVersion = "commerce-en-v1"
)

type BusinessProfile struct {
	ID                 string    `gorm:"type:uuid;primaryKey" json:"id"`
	TradingName        string    `json:"trading_name"`
	LegalName          string    `json:"legal_name,omitempty"`
	Address            string    `json:"address"`
	Phone              string    `json:"phone"`
	Email              string    `json:"email,omitempty"`
	LogoURL            string    `json:"logo_url,omitempty"`
	Currency           string    `json:"currency"`
	Timezone           string    `json:"timezone"`
	TaxIdentifier      string    `json:"tax_identifier,omitempty"`
	TradeLicenseNumber string    `json:"trade_license_number,omitempty"`
	TaxInvoiceEnabled  bool      `json:"tax_invoice_enabled"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

func (BusinessProfile) TableName() string { return "business_profiles" }

type BusinessProfileInput struct {
	TradingName        string `json:"trading_name"`
	LegalName          string `json:"legal_name"`
	Address            string `json:"address"`
	Phone              string `json:"phone"`
	Email              string `json:"email"`
	LogoURL            string `json:"logo_url"`
	TaxIdentifier      string `json:"tax_identifier"`
	TradeLicenseNumber string `json:"trade_license_number"`
}

const (
	ManualPaymentBKash = "bkash_manual"
	ManualPaymentNagad = "nagad_manual"
)

type ManualPaymentMethod struct {
	Method       string    `gorm:"primaryKey" json:"method"`
	Enabled      bool      `json:"enabled"`
	DisplayLabel string    `json:"display_label"`
	Destination  string    `json:"destination"`
	Instructions string    `json:"instructions"`
	CreatedAt    time.Time `json:"-"`
	UpdatedAt    time.Time `json:"-"`
}

func (ManualPaymentMethod) TableName() string { return "manual_payment_methods" }

type ManualPaymentMethodInput struct {
	Method       string `json:"method"`
	Enabled      bool   `json:"enabled"`
	DisplayLabel string `json:"display_label"`
	Destination  string `json:"destination"`
	Instructions string `json:"instructions"`
}

type ManualPaymentMethodsInput struct {
	Methods []ManualPaymentMethodInput `json:"methods"`
}

// PublicManualPaymentMethod deliberately contains display-only checkout data.
// Operational metadata and any future gateway credentials must never be added.
type PublicManualPaymentMethod struct {
	Method       string `json:"method"`
	DisplayLabel string `json:"display_label"`
	Destination  string `json:"destination"`
	Instructions string `json:"instructions"`
}

type Document struct {
	ID               string          `gorm:"type:uuid;primaryKey" json:"id"`
	OrderID          string          `gorm:"type:uuid;not null" json:"order_id"`
	PaymentID        *string         `gorm:"type:uuid" json:"payment_id,omitempty"`
	ParentDocumentID *string         `gorm:"type:uuid" json:"parent_document_id,omitempty"`
	DocumentNumber   string          `json:"document_number"`
	DocumentType     string          `json:"document_type"`
	Status           string          `json:"status"`
	Currency         string          `json:"currency"`
	Amount           int             `json:"amount"`
	Reason           string          `json:"reason,omitempty"`
	Snapshot         json.RawMessage `gorm:"type:jsonb" json:"snapshot"`
	ContentHash      string          `json:"content_hash"`
	TemplateVersion  string          `json:"template_version"`
	IdempotencyKey   string          `json:"-"`
	IssuedAt         time.Time       `json:"issued_at"`
	VoidedAt         *time.Time      `json:"voided_at,omitempty"`
	ReversedAt       *time.Time      `json:"reversed_at,omitempty"`
	CreatedAt        time.Time       `json:"created_at"`
	UpdatedAt        time.Time       `json:"updated_at"`
}

func (Document) TableName() string { return "financial_documents" }

type DocumentSummary struct {
	ID               string    `json:"id"`
	OrderID          string    `json:"order_id"`
	PaymentID        *string   `json:"payment_id,omitempty"`
	ParentDocumentID *string   `json:"parent_document_id,omitempty"`
	DocumentNumber   string    `json:"document_number"`
	DocumentType     string    `json:"document_type"`
	Status           string    `json:"status"`
	Currency         string    `json:"currency"`
	Amount           int       `json:"amount"`
	Reason           string    `json:"reason,omitempty"`
	IssuedAt         time.Time `json:"issued_at"`
}

func ToSummary(d Document) DocumentSummary {
	return DocumentSummary{ID: d.ID, OrderID: d.OrderID, PaymentID: d.PaymentID, ParentDocumentID: d.ParentDocumentID, DocumentNumber: d.DocumentNumber, DocumentType: d.DocumentType, Status: d.Status, Currency: d.Currency, Amount: d.Amount, Reason: d.Reason, IssuedAt: d.IssuedAt}
}

type IssuerSnapshot struct {
	TradingName   string `json:"trading_name"`
	LegalName     string `json:"legal_name,omitempty"`
	Address       string `json:"address"`
	Phone         string `json:"phone"`
	Email         string `json:"email,omitempty"`
	LogoURL       string `json:"logo_url,omitempty"`
	TaxIdentifier string `json:"tax_identifier,omitempty"`
}

type CustomerSnapshot struct {
	Name            string `json:"name"`
	Phone           string `json:"phone"`
	Email           string `json:"email,omitempty"`
	BillingAddress  string `json:"billing_address"`
	DeliveryAddress string `json:"delivery_address"`
	District        string `json:"district,omitempty"`
	Area            string `json:"area,omitempty"`
}

type LineSnapshot struct {
	ProductName  string `json:"product_name"`
	VariantLabel string `json:"variant_label,omitempty"`
	SKU          string `json:"sku,omitempty"`
	Quantity     int    `json:"quantity"`
	UnitPrice    int    `json:"unit_price"`
	LineTotal    int    `json:"line_total"`
}

type TotalsSnapshot struct {
	Subtotal               int `json:"subtotal"`
	Discount               int `json:"discount"`
	CouponDiscount         int `json:"coupon_discount"`
	DeliveryCharge         int `json:"delivery_charge"`
	CouponShippingDiscount int `json:"coupon_shipping_discount"`
	RoundingAdjustment     int `json:"rounding_adjustment"`
	Total                  int `json:"total"`
	Paid                   int `json:"paid"`
	Due                    int `json:"due"`
}

type PaymentScheduleSnapshot struct {
	PaymentPlan            string     `json:"payment_plan"`
	AdvanceRequired        int        `json:"advance_required"`
	RemainingBalance       int        `json:"remaining_balance"`
	PrimaryMethod          string     `json:"primary_method,omitempty"`
	RemainingMethod        string     `json:"remaining_method,omitempty"`
	DropClosesAt           *time.Time `json:"drop_closes_at,omitempty"`
	EstimatedDeliveryStart *time.Time `json:"estimated_delivery_start,omitempty"`
	EstimatedDeliveryEnd   *time.Time `json:"estimated_delivery_end,omitempty"`
}

type InvoiceSnapshot struct {
	Kind             string                  `json:"kind"`
	OrderNumber      string                  `json:"order_number"`
	OrderType        string                  `json:"order_type"`
	Issuer           IssuerSnapshot          `json:"issuer"`
	Customer         CustomerSnapshot        `json:"customer"`
	Lines            []LineSnapshot          `json:"lines"`
	Totals           TotalsSnapshot          `json:"totals"`
	PaymentSchedule  PaymentScheduleSnapshot `json:"payment_schedule"`
	PricesIncludeVAT bool                    `json:"prices_include_vat"`
}

type PaymentSnapshot struct {
	Kind              string           `json:"kind"`
	OrderNumber       string           `json:"order_number"`
	InvoiceNumber     string           `json:"invoice_number"`
	Issuer            IssuerSnapshot   `json:"issuer"`
	Customer          CustomerSnapshot `json:"customer"`
	Amount            int              `json:"amount"`
	Method            string           `json:"method"`
	ExternalReference string           `json:"external_reference,omitempty"`
	Purpose           string           `json:"purpose"`
	TotalPaid         int              `json:"total_paid"`
	RemainingBalance  int              `json:"remaining_balance"`
}

type CreditSnapshot struct {
	Kind          string           `json:"kind"`
	OrderNumber   string           `json:"order_number"`
	InvoiceNumber string           `json:"invoice_number"`
	Issuer        IssuerSnapshot   `json:"issuer"`
	Customer      CustomerSnapshot `json:"customer"`
	Amount        int              `json:"amount"`
	Reason        string           `json:"reason"`
}

type Actor struct {
	Type string
	ID   string
}
