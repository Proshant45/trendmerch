package drops

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// --- Status Constants ---

const (
	DropStatusDraft              = "draft"
	DropStatusScheduled          = "scheduled"
	DropStatusLive               = "live"
	DropStatusClosed             = "closed"
	DropStatusProductionPending  = "production_pending"
	DropStatusInProduction       = "in_production"
	DropStatusProductionComplete = "production_complete"
	// DropStatusFulfilled is retained as a source-compatibility alias. It is not
	// persisted or exposed by the lifecycle API.
	DropStatusFulfilled = DropStatusProductionComplete
	DropStatusArchived  = "archived"
	DropStatusCancelled = "cancelled"
)

// terminalStatuses are statuses from which no further transitions are allowed.
var terminalStatuses = map[string]bool{
	DropStatusArchived:  true,
	DropStatusCancelled: true,
}

// allowedTransitions maps each status to the set of statuses it can move to.
var allowedTransitions = map[string]map[string]bool{
	DropStatusDraft:             {DropStatusScheduled: true, DropStatusLive: true, DropStatusCancelled: true},
	DropStatusScheduled:         {DropStatusLive: true, DropStatusCancelled: true},
	DropStatusLive:              {DropStatusClosed: true, DropStatusCancelled: true},
	DropStatusClosed:            {DropStatusProductionPending: true, DropStatusCancelled: true},
	DropStatusProductionPending: {DropStatusInProduction: true, DropStatusCancelled: true},
	DropStatusInProduction:      {DropStatusFulfilled: true},
	DropStatusFulfilled:         {DropStatusArchived: true},
}

// IsValidDropStatus returns true if the given string is a recognized drop status.
func IsValidDropStatus(s string) bool {
	switch s {
	case DropStatusDraft, DropStatusScheduled, DropStatusLive,
		DropStatusClosed, DropStatusProductionPending,
		DropStatusInProduction, DropStatusFulfilled, DropStatusArchived,
		DropStatusCancelled:
		return true
	}
	return false
}

// IsTerminalStatus returns true if the drop is in a terminal status.
func IsTerminalStatus(s string) bool {
	return terminalStatuses[s]
}

// CanTransition checks whether moving from one status to another is allowed.
func CanTransition(from, to string) bool {
	targets, ok := allowedTransitions[from]
	if !ok {
		return false
	}
	return targets[to]
}

// --- Payment Rule Constants ---

const (
	PaymentRuleFullPayment         = "full_payment"
	PaymentRuleAdvanceRequired     = "advance_required"
	PaymentRuleCODRemainingAllowed = "cod_remaining_allowed"
)

// IsValidPaymentRule returns true if the given string is a recognized payment rule.
func IsValidPaymentRule(s string) bool {
	switch s {
	case PaymentRuleFullPayment, PaymentRuleAdvanceRequired, PaymentRuleCODRemainingAllowed:
		return true
	}
	return false
}

// --- Modifiable Status Helpers ---

// isDropModifiable returns true if the drop is not in a terminal status.
func isDropModifiable(status string) bool {
	return !IsTerminalStatus(status)
}

// canAddRemoveProducts returns true if products can be added to or removed from the drop.
func canAddRemoveProducts(status string) bool {
	return status == DropStatusDraft || status == DropStatusScheduled
}

// canEditDropProduct returns true while commercial terms are still editable.
func canEditDropProduct(status string) bool {
	switch status {
	case DropStatusDraft, DropStatusScheduled:
		return true
	}
	return false
}

// --- Cross-Module Adapter ---

// ProductSummary holds the minimal product data the drops module needs.
type ProductSummary struct {
	ID        string
	Name      string
	Slug      string
	BasePrice int
	Status    string
}

// VariantSummary is the catalog information needed to validate and describe a
// selected preorder variant without exposing catalog persistence to callers.
type VariantSummary struct {
	ID        string
	ProductID string
	SKU       string
	Active    bool
}

// ProductReader is the cross-module interface used by the drops service
// to validate product existence and read display fields. It is implemented
// by the catalog adapter in catalog_adapter.go.
type ProductReader interface {
	FindProductByID(ctx context.Context, id string) (*ProductSummary, error)
	FindVariantByID(ctx context.Context, id string) (*VariantSummary, error)
}

// --- GORM Models ---

type Drop struct {
	ID                       string     `gorm:"type:uuid;primaryKey" json:"id"`
	Code                     string     `gorm:"type:text;uniqueIndex;not null" json:"code"`
	Name                     string     `gorm:"type:text;not null" json:"name"`
	Slug                     string     `gorm:"type:text;uniqueIndex;not null" json:"slug"`
	Theme                    string     `gorm:"type:text" json:"theme,omitempty"`
	Description              string     `gorm:"type:text" json:"description,omitempty"`
	Status                   string     `gorm:"type:text;not null;default:draft" json:"status"`
	StartsAt                 *time.Time `json:"starts_at,omitempty"`
	ClosesAt                 *time.Time `json:"closes_at,omitempty"`
	EstimatedProductionStart *time.Time `json:"estimated_production_start,omitempty"`
	EstimatedDeliveryStart   *time.Time `json:"estimated_delivery_start,omitempty"`
	EstimatedDeliveryEnd     *time.Time `json:"estimated_delivery_end,omitempty"`
	PaymentRule              string     `gorm:"type:text;not null;default:advance_required" json:"payment_rule"`
	CorrectionWindowMinutes  int        `gorm:"not null;default:1440" json:"correction_window_minutes"`
	ActiveTermsVersion       int        `gorm:"not null;default:0" json:"active_terms_version"`
	AdvanceAmount            *int       `gorm:"column:advance_amount" json:"advance_amount,omitempty"`
	MinimumOrderThreshold    *int       `json:"minimum_order_threshold,omitempty"`
	SocialPostURL            string     `gorm:"type:text" json:"social_post_url,omitempty"`
	ScheduledAt              *time.Time `json:"scheduled_at,omitempty"`
	ActivatedAt              *time.Time `json:"activated_at,omitempty"`
	ClosedAt                 *time.Time `json:"closed_at,omitempty"`
	FinalizedAt              *time.Time `json:"finalized_at,omitempty"`
	ProductionCompletedAt    *time.Time `json:"production_completed_at,omitempty"`
	CancelledAt              *time.Time `json:"cancelled_at,omitempty"`
	ArchivedAt               *time.Time `json:"archived_at,omitempty"`
	LegacyLifecycle          bool       `json:"legacy_lifecycle"`
	CreatedAt                time.Time  `json:"created_at"`
	UpdatedAt                time.Time  `json:"updated_at"`
}

func (Drop) TableName() string { return "drops" }

func (d *Drop) BeforeCreate(tx *gorm.DB) error {
	if d.ID == "" {
		id, err := uuid.NewV7()
		if err != nil {
			return err
		}
		d.ID = id.String()
	}
	if d.Status == "" {
		d.Status = DropStatusDraft
	}
	if d.PaymentRule == "" {
		d.PaymentRule = PaymentRuleAdvanceRequired
	}
	if d.CorrectionWindowMinutes == 0 {
		d.CorrectionWindowMinutes = 1440
	}
	d.Slug = strings.ToLower(strings.TrimSpace(d.Slug))
	return nil
}

type DropProduct struct {
	ID                string    `gorm:"type:uuid;primaryKey" json:"id"`
	DropID            string    `gorm:"type:uuid;not null" json:"drop_id"`
	ProductID         string    `gorm:"type:uuid;not null" json:"product_id"`
	SortOrder         int       `gorm:"not null;default:0" json:"sort_order"`
	Featured          bool      `gorm:"not null;default:false" json:"featured"`
	DropPrice         *int      `gorm:"column:drop_price" json:"drop_price,omitempty"`
	ProductionMinimum *int      `gorm:"column:production_minimum" json:"production_minimum,omitempty"`
	CreatedAt         time.Time `json:"created_at"`
}

type DropVariant struct {
	ID              string    `gorm:"type:uuid;primaryKey" json:"id"`
	DropProductID   string    `gorm:"type:uuid;not null" json:"drop_product_id"`
	VariantID       string    `gorm:"type:uuid;not null" json:"variant_id"`
	PreorderPrice   int       `gorm:"not null" json:"preorder_price"`
	RequiredAdvance int       `gorm:"not null" json:"required_advance"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

type ActiveTermVariant struct {
	ID              string
	DropID          string
	ProductID       string
	VariantID       string
	PreorderPrice   int
	RequiredAdvance int
}

func (DropVariant) TableName() string { return "drop_variants" }

func (dv *DropVariant) BeforeCreate(tx *gorm.DB) error {
	if dv.ID == "" {
		id, err := uuid.NewV7()
		if err != nil {
			return err
		}
		dv.ID = id.String()
	}
	return nil
}

func (DropProduct) TableName() string { return "drop_products" }

func (dp *DropProduct) BeforeCreate(tx *gorm.DB) error {
	if dp.ID == "" {
		id, err := uuid.NewV7()
		if err != nil {
			return err
		}
		dp.ID = id.String()
	}
	return nil
}

// --- Request Types ---

type CreateDropRequest struct {
	Code                     string     `json:"code"`
	Name                     string     `json:"name" binding:"required"`
	Slug                     string     `json:"slug"`
	Theme                    string     `json:"theme"`
	Description              string     `json:"description"`
	StartsAt                 *time.Time `json:"starts_at"`
	ClosesAt                 *time.Time `json:"closes_at"`
	EstimatedProductionStart *time.Time `json:"estimated_production_start"`
	EstimatedDeliveryStart   *time.Time `json:"estimated_delivery_start"`
	EstimatedDeliveryEnd     *time.Time `json:"estimated_delivery_end"`
	PaymentRule              string     `json:"payment_rule"`
	AdvanceAmount            *int       `json:"advance_amount"`
	MinimumOrderThreshold    *int       `json:"minimum_order_threshold"`
	SocialPostURL            string     `json:"social_post_url"`
}

type UpdateDropRequest struct {
	Name                     *string    `json:"name"`
	Slug                     *string    `json:"slug"`
	Theme                    *string    `json:"theme"`
	Description              *string    `json:"description"`
	StartsAt                 *time.Time `json:"starts_at"`
	ClosesAt                 *time.Time `json:"closes_at"`
	EstimatedProductionStart *time.Time `json:"estimated_production_start"`
	EstimatedDeliveryStart   *time.Time `json:"estimated_delivery_start"`
	EstimatedDeliveryEnd     *time.Time `json:"estimated_delivery_end"`
	PaymentRule              *string    `json:"payment_rule"`
	AdvanceAmount            *int       `json:"advance_amount"`
	MinimumOrderThreshold    *int       `json:"minimum_order_threshold"`
	SocialPostURL            *string    `json:"social_post_url"`
}

type UpdateDropStatusRequest struct {
	Status string `json:"status" binding:"required"`
}

type AddDropProductRequest struct {
	ProductID         string `json:"product_id" binding:"required"`
	SortOrder         int    `json:"sort_order"`
	Featured          bool   `json:"featured"`
	DropPrice         *int   `json:"drop_price"`
	ProductionMinimum *int   `json:"production_minimum"`
}

type UpdateDropProductRequest struct {
	SortOrder         *int  `json:"sort_order"`
	Featured          *bool `json:"featured"`
	DropPrice         *int  `json:"drop_price"`
	ProductionMinimum *int  `json:"production_minimum"`
}

type AddDropVariantRequest struct {
	VariantID       string `json:"variant_id" binding:"required"`
	PreorderPrice   int    `json:"preorder_price" binding:"required"`
	RequiredAdvance int    `json:"required_advance" binding:"required"`
}

type UpdateDropVariantRequest struct {
	PreorderPrice   *int `json:"preorder_price"`
	RequiredAdvance *int `json:"required_advance"`
}

type DropFilter struct {
	Status string
	Search string
}

// --- Response Types ---

type DropResponse struct {
	ID                       string     `json:"id"`
	Code                     string     `json:"code"`
	Name                     string     `json:"name"`
	Slug                     string     `json:"slug"`
	Theme                    string     `json:"theme,omitempty"`
	Description              string     `json:"description,omitempty"`
	Status                   string     `json:"status"`
	StartsAt                 *time.Time `json:"starts_at,omitempty"`
	ClosesAt                 *time.Time `json:"closes_at,omitempty"`
	EstimatedProductionStart *time.Time `json:"estimated_production_start,omitempty"`
	EstimatedDeliveryStart   *time.Time `json:"estimated_delivery_start,omitempty"`
	EstimatedDeliveryEnd     *time.Time `json:"estimated_delivery_end,omitempty"`
	PaymentRule              string     `json:"payment_rule"`
	CorrectionWindowMinutes  int        `json:"correction_window_minutes"`
	ActiveTermsVersion       int        `json:"active_terms_version"`
	AdvanceAmount            *int       `json:"advance_amount,omitempty"`
	MinimumOrderThreshold    *int       `json:"minimum_order_threshold,omitempty"`
	SocialPostURL            string     `json:"social_post_url,omitempty"`
	ScheduledAt              *time.Time `json:"scheduled_at,omitempty"`
	ActivatedAt              *time.Time `json:"activated_at,omitempty"`
	ClosedAt                 *time.Time `json:"closed_at,omitempty"`
	FinalizedAt              *time.Time `json:"finalized_at,omitempty"`
	ProductionCompletedAt    *time.Time `json:"production_completed_at,omitempty"`
	CancelledAt              *time.Time `json:"cancelled_at,omitempty"`
	ArchivedAt               *time.Time `json:"archived_at,omitempty"`
	LegacyLifecycle          bool       `json:"legacy_lifecycle"`
	CreatedAt                time.Time  `json:"created_at"`
	UpdatedAt                time.Time  `json:"updated_at"`
}

type DropDetailResponse struct {
	DropResponse
	Products []DropProductResponse `json:"products"`
}

// PublicDropResponse is the storefront contract. It intentionally excludes
// internal production targets, relationship IDs, catalog SKUs and audit data.
type PublicDropResponse struct {
	ID                       string                      `json:"id"`
	Code                     string                      `json:"code"`
	Name                     string                      `json:"name"`
	Slug                     string                      `json:"slug"`
	Theme                    string                      `json:"theme,omitempty"`
	Description              string                      `json:"description,omitempty"`
	Status                   string                      `json:"status"`
	StartsAt                 *time.Time                  `json:"starts_at,omitempty"`
	ClosesAt                 *time.Time                  `json:"closes_at,omitempty"`
	EstimatedProductionStart *time.Time                  `json:"estimated_production_start,omitempty"`
	EstimatedDeliveryStart   *time.Time                  `json:"estimated_delivery_start,omitempty"`
	EstimatedDeliveryEnd     *time.Time                  `json:"estimated_delivery_end,omitempty"`
	PaymentRule              string                      `json:"payment_rule"`
	Products                 []PublicDropProductResponse `json:"products"`
}

type PublicDropProductResponse struct {
	ProductID   string                      `json:"product_id"`
	ProductName string                      `json:"product_name"`
	ProductSlug string                      `json:"product_slug"`
	SortOrder   int                         `json:"sort_order"`
	Featured    bool                        `json:"featured"`
	Variants    []PublicDropVariantResponse `json:"variants"`
}

type PublicDropVariantResponse struct {
	VariantID       string `json:"variant_id"`
	PreorderPrice   int    `json:"preorder_price"`
	RequiredAdvance int    `json:"required_advance"`
}

type DropProductResponse struct {
	ID                string                `json:"id"`
	DropID            string                `json:"drop_id"`
	ProductID         string                `json:"product_id"`
	ProductName       string                `json:"product_name"`
	ProductSlug       string                `json:"product_slug"`
	BasePrice         int                   `json:"base_price"`
	SortOrder         int                   `json:"sort_order"`
	Featured          bool                  `json:"featured"`
	DropPrice         *int                  `json:"drop_price,omitempty"`
	ProductionMinimum *int                  `json:"production_minimum,omitempty"`
	Variants          []DropVariantResponse `json:"variants"`
	CreatedAt         time.Time             `json:"created_at"`
}

type DropVariantResponse struct {
	ID              string    `json:"id"`
	DropProductID   string    `json:"drop_product_id"`
	VariantID       string    `json:"variant_id"`
	SKU             string    `json:"sku"`
	PreorderPrice   int       `json:"preorder_price"`
	RequiredAdvance int       `json:"required_advance"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

// --- Converters ---

func ToDropResponse(d *Drop) DropResponse {
	return DropResponse{
		ID:                       d.ID,
		Code:                     d.Code,
		Name:                     d.Name,
		Slug:                     d.Slug,
		Theme:                    d.Theme,
		Description:              d.Description,
		Status:                   d.Status,
		StartsAt:                 d.StartsAt,
		ClosesAt:                 d.ClosesAt,
		EstimatedProductionStart: d.EstimatedProductionStart,
		EstimatedDeliveryStart:   d.EstimatedDeliveryStart,
		EstimatedDeliveryEnd:     d.EstimatedDeliveryEnd,
		PaymentRule:              d.PaymentRule,
		CorrectionWindowMinutes:  d.CorrectionWindowMinutes,
		ActiveTermsVersion:       d.ActiveTermsVersion,
		AdvanceAmount:            d.AdvanceAmount,
		MinimumOrderThreshold:    d.MinimumOrderThreshold,
		SocialPostURL:            d.SocialPostURL,
		ScheduledAt:              d.ScheduledAt,
		ActivatedAt:              d.ActivatedAt,
		ClosedAt:                 d.ClosedAt,
		FinalizedAt:              d.FinalizedAt,
		ProductionCompletedAt:    d.ProductionCompletedAt,
		CancelledAt:              d.CancelledAt,
		ArchivedAt:               d.ArchivedAt,
		LegacyLifecycle:          d.LegacyLifecycle,
		CreatedAt:                d.CreatedAt,
		UpdatedAt:                d.UpdatedAt,
	}
}

func ToDropDetailResponse(d *Drop, products []DropProductResponse) DropDetailResponse {
	return DropDetailResponse{
		DropResponse: ToDropResponse(d),
		Products:     products,
	}
}

func ToPublicDropResponse(detail *DropDetailResponse) PublicDropResponse {
	products := make([]PublicDropProductResponse, len(detail.Products))
	for i, product := range detail.Products {
		variants := make([]PublicDropVariantResponse, len(product.Variants))
		for j, variant := range product.Variants {
			variants[j] = PublicDropVariantResponse{
				VariantID: variant.VariantID, PreorderPrice: variant.PreorderPrice,
				RequiredAdvance: variant.RequiredAdvance,
			}
		}
		products[i] = PublicDropProductResponse{
			ProductID: product.ProductID, ProductName: product.ProductName,
			ProductSlug: product.ProductSlug, SortOrder: product.SortOrder,
			Featured: product.Featured, Variants: variants,
		}
	}
	return PublicDropResponse{
		ID: detail.ID, Code: detail.Code, Name: detail.Name, Slug: detail.Slug,
		Theme: detail.Theme, Description: detail.Description, Status: detail.Status,
		StartsAt: detail.StartsAt, ClosesAt: detail.ClosesAt,
		EstimatedProductionStart: detail.EstimatedProductionStart,
		EstimatedDeliveryStart:   detail.EstimatedDeliveryStart,
		EstimatedDeliveryEnd:     detail.EstimatedDeliveryEnd,
		PaymentRule:              detail.PaymentRule, Products: products,
	}
}

func ToDropProductResponse(dp *DropProduct, ps *ProductSummary, variants []DropVariantResponse) DropProductResponse {
	return DropProductResponse{
		ID:                dp.ID,
		DropID:            dp.DropID,
		ProductID:         dp.ProductID,
		ProductName:       ps.Name,
		ProductSlug:       ps.Slug,
		BasePrice:         ps.BasePrice,
		SortOrder:         dp.SortOrder,
		Featured:          dp.Featured,
		DropPrice:         dp.DropPrice,
		ProductionMinimum: dp.ProductionMinimum,
		Variants:          variants,
		CreatedAt:         dp.CreatedAt,
	}
}

func ToDropVariantResponse(dv *DropVariant, vs *VariantSummary) DropVariantResponse {
	return DropVariantResponse{
		ID: dv.ID, DropProductID: dv.DropProductID, VariantID: dv.VariantID,
		SKU: vs.SKU, PreorderPrice: dv.PreorderPrice, RequiredAdvance: dv.RequiredAdvance,
		CreatedAt: dv.CreatedAt, UpdatedAt: dv.UpdatedAt,
	}
}
