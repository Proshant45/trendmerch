package catalog

import (
	"encoding/json"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// --- Constants ---

const (
	CategoryStatusActive   = "active"
	CategoryStatusInactive = "inactive"

	ProductStatusDraft    = "draft"
	ProductStatusActive   = "active"
	ProductStatusPaused   = "paused"
	ProductStatusArchived = "archived"

	TShirtTypeRegular      = "regular"
	TShirtTypeOversized    = "oversized"
	TShirtTypeDropShoulder = "drop-shoulder"
)

// --- GORM Models ---

type Category struct {
	ID          string     `gorm:"type:uuid;primaryKey" json:"id"`
	Name        string     `gorm:"type:text;not null" json:"name"`
	Slug        string     `gorm:"type:text;uniqueIndex;not null" json:"slug"`
	Description string     `gorm:"type:text" json:"description,omitempty"`
	SortOrder   int        `gorm:"not null;default:0" json:"sort_order"`
	Status      string     `gorm:"type:text;not null;default:active" json:"status"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	DeletedAt   *time.Time `json:"deleted_at,omitempty"`
}

func (Category) TableName() string { return "categories" }

func (c *Category) BeforeCreate(tx *gorm.DB) error {
	if c.ID == "" {
		id, err := uuid.NewV7()
		if err != nil {
			return err
		}
		c.ID = id.String()
	}
	if c.Status == "" {
		c.Status = CategoryStatusActive
	}
	c.Slug = strings.ToLower(strings.TrimSpace(c.Slug))
	return nil
}

type Product struct {
	ID          string    `gorm:"type:uuid;primaryKey" json:"id"`
	CategoryID  string    `gorm:"type:uuid;not null" json:"category_id"`
	Name        string    `gorm:"type:text;not null" json:"name"`
	Slug        string    `gorm:"type:text;uniqueIndex;not null" json:"slug"`
	Description string    `gorm:"type:text" json:"description,omitempty"`
	BasePrice   int       `gorm:"not null" json:"base_price"`
	Status      string    `gorm:"type:text;not null;default:draft" json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	Category *Category        `gorm:"foreignKey:CategoryID" json:"category,omitempty"`
	Variants []ProductVariant `gorm:"foreignKey:ProductID" json:"variants,omitempty"`
}

func (Product) TableName() string { return "products" }

func (p *Product) BeforeCreate(tx *gorm.DB) error {
	if p.ID == "" {
		id, err := uuid.NewV7()
		if err != nil {
			return err
		}
		p.ID = id.String()
	}
	if p.Status == "" {
		p.Status = ProductStatusDraft
	}
	p.Slug = strings.ToLower(strings.TrimSpace(p.Slug))
	return nil
}

type ProductVariant struct {
	ID               string    `gorm:"type:uuid;primaryKey" json:"id"`
	ProductID        string    `gorm:"type:uuid;not null" json:"product_id"`
	Size             string    `gorm:"type:text;not null" json:"size"`
	ColorName        string    `gorm:"type:text;not null" json:"color_name"`
	ColorHex         string    `gorm:"type:text" json:"color_hex,omitempty"`
	TShirtType       string    `gorm:"type:text;not null;default:regular" json:"tshirt_type"`
	PriceOverride    *int      `json:"price_override,omitempty"`
	StockQuantity    int       `gorm:"not null;default:0" json:"stock_quantity"`
	ReservedQuantity int       `gorm:"not null;default:0" json:"reserved_quantity"`
	Active           bool      `gorm:"not null;default:true" json:"active"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

func (ProductVariant) TableName() string { return "product_variants" }

func (v *ProductVariant) BeforeCreate(tx *gorm.DB) error {
	if v.ID == "" {
		id, err := uuid.NewV7()
		if err != nil {
			return err
		}
		v.ID = id.String()
	}
	if v.TShirtType == "" {
		v.TShirtType = TShirtTypeRegular
	}
	if !v.Active {
		v.Active = true
	}
	return nil
}

// AvailableStock returns the ready stock available for new orders.
func (v *ProductVariant) AvailableStock() int {
	available := v.StockQuantity - v.ReservedQuantity
	if available < 0 {
		return 0
	}
	return available
}

// --- Request Types ---

type CreateCategoryRequest struct {
	Name        string `json:"name" binding:"required"`
	Slug        string `json:"slug"`
	Description string `json:"description"`
	SortOrder   int    `json:"sort_order"`
}

type UpdateCategoryRequest struct {
	Name        *string `json:"name"`
	Slug        *string `json:"slug"`
	Description *string `json:"description"`
	SortOrder   *int    `json:"sort_order"`
	Status      *string `json:"status"`
}

type CreateProductRequest struct {
	CategoryID  string `json:"category_id" binding:"required"`
	Name        string `json:"name" binding:"required"`
	Slug        string `json:"slug"`
	Description string `json:"description"`
	BasePrice   *int   `json:"base_price" binding:"required"`
}

type UpdateProductRequest struct {
	CategoryID  *string `json:"category_id"`
	Name        *string `json:"name"`
	Slug        *string `json:"slug"`
	Description *string `json:"description"`
	BasePrice   *int    `json:"base_price"`
	Status      *string `json:"status"`
}

type CreateVariantRequest struct {
	Size          string      `json:"size" binding:"required"`
	ColorName     string      `json:"color_name" binding:"required"`
	ColorHex      string      `json:"color_hex"`
	TShirtType    string      `json:"tshirt_type"`
	PriceOverride OptionalInt `json:"price_override"`
	StockQuantity int         `json:"stock_quantity"`
}

type UpdateVariantRequest struct {
	Size          *string     `json:"size"`
	ColorName     *string     `json:"color_name"`
	ColorHex      *string     `json:"color_hex"`
	TShirtType    *string     `json:"tshirt_type"`
	PriceOverride OptionalInt `json:"price_override"`
	StockQuantity *int        `json:"stock_quantity"`
	Active        *bool       `json:"active"`
}

type ProductFilter struct {
	CategoryID string
	Status     string
}

type OptionalInt struct {
	Value int
	Set   bool
	Valid bool
}

func (o *OptionalInt) UnmarshalJSON(data []byte) error {
	o.Set = true
	if strings.EqualFold(strings.TrimSpace(string(data)), "null") {
		o.Valid = false
		o.Value = 0
		return nil
	}

	var value int
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	o.Value = value
	o.Valid = true
	return nil
}

// --- Response Types ---

type CategoryResponse struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Slug        string    `json:"slug"`
	Description string    `json:"description,omitempty"`
	SortOrder   int       `json:"sort_order"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type ProductResponse struct {
	ID          string            `json:"id"`
	CategoryID  string            `json:"category_id"`
	Name        string            `json:"name"`
	Slug        string            `json:"slug"`
	Description string            `json:"description,omitempty"`
	BasePrice   int               `json:"base_price"`
	Status      string            `json:"status"`
	CreatedAt   time.Time         `json:"created_at"`
	UpdatedAt   time.Time         `json:"updated_at"`
	Variants    []VariantResponse `json:"variants,omitempty"`
}

type VariantResponse struct {
	ID             string    `json:"id"`
	ProductID      string    `json:"product_id"`
	Size           string    `json:"size"`
	ColorName      string    `json:"color_name"`
	ColorHex       string    `json:"color_hex,omitempty"`
	TShirtType     string    `json:"tshirt_type"`
	PriceOverride  *int      `json:"price_override,omitempty"`
	ResolvedPrice  int       `json:"resolved_price"`
	StockQuantity  int       `json:"stock_quantity"`
	AvailableStock int       `json:"available_stock"`
	Active         bool      `json:"active"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// --- Converters ---

func ToCategoryResponse(c *Category) CategoryResponse {
	return CategoryResponse{
		ID:          c.ID,
		Name:        c.Name,
		Slug:        c.Slug,
		Description: c.Description,
		SortOrder:   c.SortOrder,
		Status:      c.Status,
		CreatedAt:   c.CreatedAt,
		UpdatedAt:   c.UpdatedAt,
	}
}

func ToProductResponse(p *Product) ProductResponse {
	resp := ProductResponse{
		ID:          p.ID,
		CategoryID:  p.CategoryID,
		Name:        p.Name,
		Slug:        p.Slug,
		Description: p.Description,
		BasePrice:   p.BasePrice,
		Status:      p.Status,
		CreatedAt:   p.CreatedAt,
		UpdatedAt:   p.UpdatedAt,
	}
	for i := range p.Variants {
		resp.Variants = append(resp.Variants, ToVariantResponse(&p.Variants[i], p.BasePrice))
	}
	return resp
}

func ToVariantResponse(v *ProductVariant, basePrice int) VariantResponse {
	resolved := basePrice
	var priceOverride *int
	if v.PriceOverride != nil {
		resolved = *v.PriceOverride
		priceOverride = v.PriceOverride
	}

	return VariantResponse{
		ID:             v.ID,
		ProductID:      v.ProductID,
		Size:           v.Size,
		ColorName:      v.ColorName,
		ColorHex:       v.ColorHex,
		TShirtType:     v.TShirtType,
		PriceOverride:  priceOverride,
		ResolvedPrice:  resolved,
		StockQuantity:  v.StockQuantity,
		AvailableStock: v.AvailableStock(),
		Active:         v.Active,
		CreatedAt:      v.CreatedAt,
		UpdatedAt:      v.UpdatedAt,
	}
}
