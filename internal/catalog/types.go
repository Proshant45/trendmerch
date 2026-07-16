package catalog

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// --- Constants ---

const (
	CategoryStatusActive    = "active"
	CategoryStatusInactive  = "inactive"
	HeroSlideStatusActive   = "active"
	HeroSlideStatusInactive = "inactive"

	ProductStatusDraft    = "draft"
	ProductStatusActive   = "active"
	ProductStatusPaused   = "paused"
	ProductStatusArchived = "archived"

	TShirtTypeRegular      = "regular"
	TShirtTypeOversized    = "oversized"
	TShirtTypeDropShoulder = "drop-shoulder"

	ProductImageTypeMockup    = "mockup"
	ProductImageTypeFlatlay   = "flatlay"
	ProductImageTypeLifestyle = "lifestyle"
	ProductImageTypeArtwork   = "artwork"

	ProductImageContentTypeJPEG = "image/jpeg"
	ProductImageContentTypePNG  = "image/png"
	ProductImageContentTypeWebP = "image/webp"
	ProductImageContentTypeGIF  = "image/gif"

	MaxProductImageUploadBytes int64 = 5 * 1024 * 1024

	PublicProductSortNewest    = "newest"
	PublicProductSortNameAsc   = "name_asc"
	PublicProductSortNameDesc  = "name_desc"
	PublicProductSortPriceAsc  = "price_asc"
	PublicProductSortPriceDesc = "price_desc"

	PublicProductSellingModeReadyStock = "ready_stock"
)

// --- GORM Models ---

type Category struct {
	ID               string     `gorm:"type:uuid;primaryKey" json:"id"`
	ParentCategoryID *string    `gorm:"type:uuid" json:"parent_category_id,omitempty"`
	Name             string     `gorm:"type:text;not null" json:"name"`
	Slug             string     `gorm:"type:text;uniqueIndex;not null" json:"slug"`
	Description      string     `gorm:"type:text" json:"description,omitempty"`
	SortOrder        int        `gorm:"not null;default:0" json:"sort_order"`
	Status           string     `gorm:"type:text;not null;default:active" json:"status"`
	ImageObjectKey   string     `gorm:"type:text" json:"image_object_key,omitempty"`
	ImageURL         string     `gorm:"type:text" json:"image_url,omitempty"`
	ImageAltText     string     `gorm:"type:text" json:"image_alt_text,omitempty"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
	DeletedAt        *time.Time `json:"deleted_at,omitempty"`
}

func (Category) TableName() string { return "categories" }

type HeroSlide struct {
	ID               string     `gorm:"type:uuid;primaryKey" json:"id"`
	DesktopObjectKey string     `gorm:"type:text" json:"desktop_object_key,omitempty"`
	DesktopImageURL  string     `gorm:"type:text" json:"desktop_image_url,omitempty"`
	MobileObjectKey  string     `gorm:"type:text" json:"mobile_object_key,omitempty"`
	MobileImageURL   string     `gorm:"type:text" json:"mobile_image_url,omitempty"`
	AltText          string     `gorm:"type:text;not null;default:''" json:"alt_text"`
	DestinationURL   string     `gorm:"type:text;not null" json:"destination_url"`
	SortOrder        int        `gorm:"not null;default:0" json:"sort_order"`
	Status           string     `gorm:"type:text;not null;default:inactive" json:"status"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
	DeletedAt        *time.Time `json:"deleted_at,omitempty"`
}

func (HeroSlide) TableName() string { return "hero_slides" }

func (h *HeroSlide) BeforeCreate(tx *gorm.DB) error {
	if h.ID == "" {
		id, err := uuid.NewV7()
		if err != nil {
			return err
		}
		h.ID = id.String()
	}
	if h.Status == "" {
		h.Status = HeroSlideStatusInactive
	}
	return nil
}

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
	ID               string    `gorm:"type:uuid;primaryKey" json:"id"`
	CategoryID       string    `gorm:"type:uuid;not null" json:"category_id"`
	ProductCode      string    `gorm:"type:text" json:"product_code"`
	Name             string    `gorm:"type:text;not null" json:"name"`
	Slug             string    `gorm:"type:text;uniqueIndex;not null" json:"slug"`
	Description      string    `gorm:"type:text" json:"description,omitempty"`
	ShortDescription string    `gorm:"type:text" json:"short_description,omitempty"`
	LongDescription  string    `gorm:"type:text" json:"long_description,omitempty"`
	Fabric           string    `gorm:"type:text" json:"fabric,omitempty"`
	GSM              *int      `json:"gsm,omitempty"`
	Fit              string    `gorm:"type:text" json:"fit,omitempty"`
	PrintMethod      string    `gorm:"type:text" json:"print_method,omitempty"`
	CareInstructions string    `gorm:"type:text" json:"care_instructions,omitempty"`
	CountryOfOrigin  string    `gorm:"type:text" json:"country_of_origin,omitempty"`
	BasePrice        int       `gorm:"not null" json:"base_price"`
	IsFeatured       bool      `gorm:"column:is_featured;not null;default:false" json:"is_featured"`
	Status           string    `gorm:"type:text;not null;default:draft" json:"status"`
	SellingMode      string    `gorm:"type:text;not null;default:unavailable" json:"selling_mode"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`

	Category        *Category               `gorm:"foreignKey:CategoryID" json:"category,omitempty"`
	Variants        []ProductVariant        `gorm:"foreignKey:ProductID" json:"variants,omitempty"`
	Images          []ProductImage          `gorm:"foreignKey:ProductID" json:"images,omitempty"`
	Options         []ProductOption         `gorm:"foreignKey:ProductID" json:"options,omitempty"`
	ContentSections []ProductContentSection `gorm:"foreignKey:ProductID" json:"content_sections,omitempty"`
	Sales           []ProductSale           `gorm:"foreignKey:ProductID" json:"sales,omitempty"`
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

type ProductContentSection struct {
	ID          string    `gorm:"type:uuid;primaryKey" json:"id"`
	ProductID   string    `gorm:"type:uuid;not null" json:"product_id"`
	SectionType string    `gorm:"type:text;not null" json:"section_type"`
	Title       string    `gorm:"type:text;not null" json:"title"`
	Body        string    `gorm:"type:text;not null" json:"body"`
	SortOrder   int       `gorm:"not null;default:0" json:"sort_order"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (ProductContentSection) TableName() string { return "product_content_sections" }

func (s *ProductContentSection) BeforeCreate(tx *gorm.DB) error {
	if s.ID == "" {
		s.ID = uuid.NewString()
	}
	return nil
}

type ProductSale struct {
	ID        string    `gorm:"type:uuid;primaryKey" json:"id"`
	ProductID string    `gorm:"type:uuid;not null" json:"product_id"`
	VariantID *string   `gorm:"type:uuid" json:"variant_id,omitempty"`
	SalePrice int       `gorm:"not null" json:"sale_price"`
	Label     string    `gorm:"type:text;not null" json:"label"`
	StartsAt  time.Time `json:"starts_at"`
	EndsAt    time.Time `json:"ends_at"`
	Active    bool      `gorm:"not null;default:true" json:"active"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func (ProductSale) TableName() string { return "product_sales" }

func (s *ProductSale) BeforeCreate(tx *gorm.DB) error {
	if s.ID == "" {
		s.ID = uuid.NewString()
	}
	return nil
}

type ProductOffer struct {
	Price              int        `json:"price"`
	CompareAtPrice     *int       `json:"compare_at_price,omitempty"`
	OnSale             bool       `json:"on_sale"`
	DiscountAmount     int        `json:"discount_amount"`
	DiscountPercentage int        `json:"discount_percentage"`
	SaleLabel          string     `json:"sale_label,omitempty"`
	SaleEndsAt         *time.Time `json:"sale_ends_at,omitempty"`
}

type ProductVariant struct {
	ID                  string               `gorm:"type:uuid;primaryKey" json:"id"`
	ProductID           string               `gorm:"type:uuid;not null" json:"product_id"`
	SKU                 string               `gorm:"type:text" json:"sku"`
	CombinationKey      string               `gorm:"type:text" json:"combination_key"`
	Size                string               `gorm:"type:text;not null" json:"size"`
	ColorName           string               `gorm:"type:text;not null" json:"color_name"`
	ColorHex            string               `gorm:"type:text" json:"color_hex,omitempty"`
	TShirtType          string               `gorm:"column:tshirt_type;type:text;not null;default:regular" json:"tshirt_type"`
	PriceOverride       *int                 `json:"price_override,omitempty"`
	ShippingWeightGrams *int                 `json:"shipping_weight_grams,omitempty"`
	StockQuantity       int                  `gorm:"not null;default:0" json:"stock_quantity"`
	ReservedQuantity    int                  `gorm:"not null;default:0" json:"reserved_quantity"`
	Active              bool                 `gorm:"not null;default:true" json:"active"`
	CreatedAt           time.Time            `json:"created_at"`
	UpdatedAt           time.Time            `json:"updated_at"`
	OptionValues        []ProductOptionValue `gorm:"many2many:variant_option_values;joinForeignKey:VariantID;joinReferences:OptionValueID" json:"option_values,omitempty"`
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

type ProductImage struct {
	ID        string         `gorm:"type:uuid;primaryKey" json:"id"`
	ProductID string         `gorm:"type:uuid;not null" json:"product_id"`
	ObjectKey string         `gorm:"type:text;uniqueIndex;not null" json:"object_key"`
	URL       string         `gorm:"type:text;not null" json:"url"`
	AltText   string         `gorm:"type:text" json:"alt_text,omitempty"`
	ImageType string         `gorm:"type:text;not null" json:"image_type"`
	SortOrder int            `gorm:"not null;default:0" json:"sort_order"`
	IsPrimary bool           `gorm:"not null;default:false" json:"is_primary"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

func (ProductImage) TableName() string { return "product_images" }

func (i *ProductImage) BeforeCreate(tx *gorm.DB) error {
	if i.ID == "" {
		id, err := uuid.NewV7()
		if err != nil {
			return err
		}
		i.ID = id.String()
	}
	return nil
}

type ImageUploadSigner interface {
	PresignImageUpload(ctx context.Context, objectKey string, contentType string, contentLength int64) (uploadURL string, publicURL string, expiresAt time.Time, err error)
}

// --- Request Types ---

type CreateCategoryRequest struct {
	Name             string  `json:"name" binding:"required"`
	Slug             string  `json:"slug"`
	Description      string  `json:"description"`
	SortOrder        int     `json:"sort_order"`
	ParentCategoryID *string `json:"parent_category_id"`
}

type UpdateCategoryRequest struct {
	Name             *string        `json:"name"`
	Slug             *string        `json:"slug"`
	Description      *string        `json:"description"`
	SortOrder        *int           `json:"sort_order"`
	Status           *string        `json:"status"`
	ParentCategoryID OptionalString `json:"parent_category_id"`
}

type SetCategoryImageRequest struct {
	ObjectKey string `json:"object_key" binding:"required"`
	URL       string `json:"url" binding:"required"`
	AltText   string `json:"alt_text"`
}

type CreateHeroSlideRequest struct {
	DesktopObjectKey string `json:"desktop_object_key"`
	DesktopImageURL  string `json:"desktop_image_url"`
	MobileObjectKey  string `json:"mobile_object_key"`
	MobileImageURL   string `json:"mobile_image_url"`
	AltText          string `json:"alt_text"`
	DestinationURL   string `json:"destination_url"`
	SortOrder        int    `json:"sort_order"`
	Status           string `json:"status"`
}

type UpdateHeroSlideRequest struct {
	DesktopObjectKey *string `json:"desktop_object_key"`
	DesktopImageURL  *string `json:"desktop_image_url"`
	MobileObjectKey  *string `json:"mobile_object_key"`
	MobileImageURL   *string `json:"mobile_image_url"`
	AltText          *string `json:"alt_text"`
	DestinationURL   *string `json:"destination_url"`
	SortOrder        *int    `json:"sort_order"`
	Status           *string `json:"status"`
}

type OptionalString struct {
	Value string
	Set   bool
}

func (o *OptionalString) UnmarshalJSON(data []byte) error {
	o.Set = true
	if strings.EqualFold(strings.TrimSpace(string(data)), "null") {
		o.Value = ""
		return nil
	}
	return json.Unmarshal(data, &o.Value)
}

type CreateProductRequest struct {
	CategoryID       string                       `json:"category_id" binding:"required"`
	Name             string                       `json:"name" binding:"required"`
	Slug             string                       `json:"slug"`
	Description      string                       `json:"description"`
	ShortDescription string                       `json:"short_description"`
	LongDescription  string                       `json:"long_description"`
	Fabric           string                       `json:"fabric"`
	GSM              *int                         `json:"gsm"`
	Fit              string                       `json:"fit"`
	PrintMethod      string                       `json:"print_method"`
	CareInstructions string                       `json:"care_instructions"`
	CountryOfOrigin  string                       `json:"country_of_origin"`
	ContentSections  []ProductContentSectionInput `json:"content_sections"`
	BasePrice        *int                         `json:"base_price" binding:"required"`
	IsFeatured       bool                         `json:"is_featured"`
}

type UpdateProductRequest struct {
	CategoryID       *string                       `json:"category_id"`
	Name             *string                       `json:"name"`
	Slug             *string                       `json:"slug"`
	Description      *string                       `json:"description"`
	ShortDescription *string                       `json:"short_description"`
	LongDescription  *string                       `json:"long_description"`
	Fabric           *string                       `json:"fabric"`
	GSM              OptionalInt                   `json:"gsm"`
	Fit              *string                       `json:"fit"`
	PrintMethod      *string                       `json:"print_method"`
	CareInstructions *string                       `json:"care_instructions"`
	CountryOfOrigin  *string                       `json:"country_of_origin"`
	ContentSections  *[]ProductContentSectionInput `json:"content_sections"`
	BasePrice        *int                          `json:"base_price"`
	IsFeatured       *bool                         `json:"is_featured"`
	Status           *string                       `json:"status"`
}

type ProductContentSectionInput struct {
	SectionType string `json:"section_type"`
	Title       string `json:"title"`
	Body        string `json:"body"`
	SortOrder   int    `json:"sort_order"`
}

type UpdateProductContentSectionRequest struct {
	SectionType string `json:"section_type"`
	Title       string `json:"title"`
	Body        string `json:"body"`
}

type ReorderProductContentSectionsRequest struct {
	SectionIDs []string `json:"section_ids"`
}

type ProductSaleRequest struct {
	ProductID string    `json:"product_id"`
	VariantID *string   `json:"variant_id"`
	SalePrice int       `json:"sale_price"`
	Label     string    `json:"label"`
	StartsAt  time.Time `json:"starts_at"`
	EndsAt    time.Time `json:"ends_at"`
	Active    bool      `json:"active"`
}

type ProductContentSectionResponse struct {
	ID          string `json:"id"`
	SectionType string `json:"section_type"`
	Title       string `json:"title"`
	Body        string `json:"body"`
	SortOrder   int    `json:"sort_order"`
}

type ProductSaleResponse struct {
	ID        string    `json:"id"`
	ProductID string    `json:"product_id"`
	VariantID *string   `json:"variant_id,omitempty"`
	SalePrice int       `json:"sale_price"`
	Label     string    `json:"label"`
	StartsAt  time.Time `json:"starts_at"`
	EndsAt    time.Time `json:"ends_at"`
	Active    bool      `json:"active"`
}

// UpdateVariantMerchandisingRequest intentionally excludes SKU, option values,
// and stock. Variant identity is generated from product options and inventory is
// changed only through the auditable inventory ledger.
type UpdateVariantMerchandisingRequest struct {
	PriceOverride       OptionalInt `json:"price_override"`
	ShippingWeightGrams OptionalInt `json:"shipping_weight_grams"`
	Active              *bool       `json:"active"`
}

type UpdateProductVariantsShippingWeightRequest struct {
	ShippingWeightGrams int `json:"shipping_weight_grams" binding:"required"`
}

type CreateImageUploadURLRequest struct {
	Filename      string `json:"filename"`
	ContentType   string `json:"content_type" binding:"required"`
	ContentLength int64  `json:"content_length" binding:"required"`
}

type CreateProductImageRequest struct {
	ObjectKey string `json:"object_key" binding:"required"`
	URL       string `json:"url" binding:"required"`
	AltText   string `json:"alt_text"`
	ImageType string `json:"image_type" binding:"required"`
	SortOrder int    `json:"sort_order"`
	IsPrimary bool   `json:"is_primary"`
}

type UpdateProductImageRequest struct {
	AltText   *string `json:"alt_text"`
	ImageType *string `json:"image_type"`
	SortOrder *int    `json:"sort_order"`
	IsPrimary *bool   `json:"is_primary"`
}

type ProductFilter struct {
	CategoryID string
	Status     string
}

type PublicProductFilter struct {
	CategorySlug string
	Featured     *bool
	Search       string
	Page         int
	Limit        int
	Sort         string
	SellingMode  string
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
	ID               string    `json:"id"`
	ParentCategoryID *string   `json:"parent_category_id,omitempty"`
	Name             string    `json:"name"`
	Slug             string    `json:"slug"`
	Description      string    `json:"description,omitempty"`
	SortOrder        int       `json:"sort_order"`
	Status           string    `json:"status"`
	ImageObjectKey   string    `json:"image_object_key,omitempty"`
	ImageURL         string    `json:"image_url,omitempty"`
	ImageAltText     string    `json:"image_alt_text,omitempty"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

type PublicCategoryResponse struct {
	ID               string  `json:"id"`
	ParentCategoryID *string `json:"parent_category_id,omitempty"`
	Name             string  `json:"name"`
	Slug             string  `json:"slug"`
	Description      string  `json:"description,omitempty"`
	SortOrder        int     `json:"sort_order"`
	Status           string  `json:"status"`
	ImageURL         string  `json:"image_url,omitempty"`
	ImageAltText     string  `json:"image_alt_text,omitempty"`
}

type HeroSlideResponse struct {
	ID               string    `json:"id"`
	DesktopObjectKey string    `json:"desktop_object_key,omitempty"`
	DesktopImageURL  string    `json:"desktop_image_url,omitempty"`
	MobileObjectKey  string    `json:"mobile_object_key,omitempty"`
	MobileImageURL   string    `json:"mobile_image_url,omitempty"`
	AltText          string    `json:"alt_text"`
	DestinationURL   string    `json:"destination_url"`
	SortOrder        int       `json:"sort_order"`
	Status           string    `json:"status"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

type PublicHeroSlideResponse struct {
	ID              string `json:"id"`
	DesktopImageURL string `json:"desktop_image_url"`
	MobileImageURL  string `json:"mobile_image_url,omitempty"`
	AltText         string `json:"alt_text"`
	DestinationURL  string `json:"destination_url"`
	SortOrder       int    `json:"sort_order"`
	Status          string `json:"status"`
}

type ProductResponse struct {
	ID               string                          `json:"id"`
	CategoryID       string                          `json:"category_id"`
	ProductCode      string                          `json:"product_code"`
	Name             string                          `json:"name"`
	Slug             string                          `json:"slug"`
	Description      string                          `json:"description,omitempty"`
	ShortDescription string                          `json:"short_description,omitempty"`
	LongDescription  string                          `json:"long_description,omitempty"`
	Fabric           string                          `json:"fabric,omitempty"`
	GSM              *int                            `json:"gsm,omitempty"`
	Fit              string                          `json:"fit,omitempty"`
	PrintMethod      string                          `json:"print_method,omitempty"`
	CareInstructions string                          `json:"care_instructions,omitempty"`
	CountryOfOrigin  string                          `json:"country_of_origin,omitempty"`
	ContentSections  []ProductContentSectionResponse `json:"content_sections,omitempty"`
	Sales            []ProductSaleResponse           `json:"sales,omitempty"`
	BasePrice        int                             `json:"base_price"`
	IsFeatured       bool                            `json:"is_featured"`
	Status           string                          `json:"status"`
	SellingMode      string                          `json:"selling_mode"`
	CreatedAt        time.Time                       `json:"created_at"`
	UpdatedAt        time.Time                       `json:"updated_at"`
	Variants         []VariantResponse               `json:"variants,omitempty"`
	Images           []ProductImageResponse          `json:"images,omitempty"`
	Options          []ProductOption                 `json:"options,omitempty"`
}

type VariantResponse struct {
	ID                  string               `json:"id"`
	ProductID           string               `json:"product_id"`
	SKU                 string               `json:"sku"`
	CombinationKey      string               `json:"combination_key"`
	Size                string               `json:"size"`
	ColorName           string               `json:"color_name"`
	ColorHex            string               `json:"color_hex,omitempty"`
	TShirtType          string               `json:"tshirt_type"`
	PriceOverride       *int                 `json:"price_override,omitempty"`
	ShippingWeightGrams *int                 `json:"shipping_weight_grams,omitempty"`
	ResolvedPrice       int                  `json:"resolved_price"`
	StockQuantity       int                  `json:"stock_quantity"`
	AvailableStock      int                  `json:"available_stock"`
	Active              bool                 `json:"active"`
	CreatedAt           time.Time            `json:"created_at"`
	UpdatedAt           time.Time            `json:"updated_at"`
	OptionValues        []ProductOptionValue `json:"option_values,omitempty"`
}

type ProductImageResponse struct {
	ID        string    `json:"id"`
	ProductID string    `json:"product_id"`
	ObjectKey string    `json:"object_key"`
	URL       string    `json:"url"`
	AltText   string    `json:"alt_text,omitempty"`
	ImageType string    `json:"image_type"`
	SortOrder int       `json:"sort_order"`
	IsPrimary bool      `json:"is_primary"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type ImageUploadURLResponse struct {
	ObjectKey string    `json:"object_key"`
	UploadURL string    `json:"upload_url"`
	PublicURL string    `json:"public_url"`
	ExpiresAt time.Time `json:"expires_at"`
}

type AvailabilitySummary struct {
	Available             bool `json:"available"`
	AvailableStockTotal   int  `json:"available_stock_total"`
	VariantCount          int  `json:"variant_count"`
	AvailableVariantCount int  `json:"available_variant_count"`
}

type PublicProductResponse struct {
	Name             string                          `json:"name"`
	Slug             string                          `json:"slug"`
	Description      string                          `json:"description,omitempty"`
	ShortDescription string                          `json:"short_description,omitempty"`
	LongDescription  string                          `json:"long_description,omitempty"`
	Fabric           string                          `json:"fabric,omitempty"`
	GSM              *int                            `json:"gsm,omitempty"`
	Fit              string                          `json:"fit,omitempty"`
	PrintMethod      string                          `json:"print_method,omitempty"`
	CareInstructions string                          `json:"care_instructions,omitempty"`
	CountryOfOrigin  string                          `json:"country_of_origin,omitempty"`
	ContentSections  []ProductContentSectionResponse `json:"content_sections,omitempty"`
	BasePrice        int                             `json:"base_price"`
	IsFeatured       bool                            `json:"is_featured"`
	SellingMode      string                          `json:"selling_mode"`
	Availability     AvailabilitySummary             `json:"availability"`
	Variants         []PublicVariantResponse         `json:"variants,omitempty"`
	Images           []PublicProductImageResponse    `json:"images,omitempty"`
}

type PublicVariantResponse struct {
	ID             string               `json:"id"`
	SKU            string               `json:"sku"`
	CombinationKey string               `json:"combination_key"`
	Size           string               `json:"size"`
	ColorName      string               `json:"color_name"`
	ColorHex       string               `json:"color_hex,omitempty"`
	TShirtType     string               `json:"tshirt_type"`
	ResolvedPrice  int                  `json:"resolved_price"`
	Offer          ProductOffer         `json:"offer"`
	AvailableStock int                  `json:"available_stock"`
	OptionValues   []ProductOptionValue `json:"option_values,omitempty"`
}

type PublicProductImageResponse struct {
	URL       string `json:"url"`
	AltText   string `json:"alt_text,omitempty"`
	ImageType string `json:"image_type"`
	SortOrder int    `json:"sort_order"`
	IsPrimary bool   `json:"is_primary"`
}

type PublicProductListResponse struct {
	Total int64                   `json:"total"`
	Page  int                     `json:"page"`
	Limit int                     `json:"limit"`
	Data  []PublicProductResponse `json:"data"`
}

// --- Converters ---

func ToCategoryResponse(c *Category) CategoryResponse {
	return CategoryResponse{
		ID:               c.ID,
		ParentCategoryID: c.ParentCategoryID,
		Name:             c.Name,
		Slug:             c.Slug,
		Description:      c.Description,
		SortOrder:        c.SortOrder,
		Status:           c.Status,
		ImageObjectKey:   c.ImageObjectKey,
		ImageURL:         c.ImageURL,
		ImageAltText:     c.ImageAltText,
		CreatedAt:        c.CreatedAt,
		UpdatedAt:        c.UpdatedAt,
	}
}

func ToHeroSlideResponse(h *HeroSlide) HeroSlideResponse {
	return HeroSlideResponse{
		ID: h.ID, DesktopObjectKey: h.DesktopObjectKey, DesktopImageURL: h.DesktopImageURL,
		MobileObjectKey: h.MobileObjectKey, MobileImageURL: h.MobileImageURL,
		AltText: h.AltText, DestinationURL: h.DestinationURL, SortOrder: h.SortOrder,
		Status: h.Status, CreatedAt: h.CreatedAt, UpdatedAt: h.UpdatedAt,
	}
}

func ToPublicCategoryResponse(c *Category) PublicCategoryResponse {
	return PublicCategoryResponse{ID: c.ID, ParentCategoryID: c.ParentCategoryID, Name: c.Name, Slug: c.Slug, Description: c.Description, SortOrder: c.SortOrder, Status: c.Status, ImageURL: c.ImageURL, ImageAltText: c.ImageAltText}
}

func ToPublicHeroSlideResponse(h *HeroSlide) PublicHeroSlideResponse {
	return PublicHeroSlideResponse{ID: h.ID, DesktopImageURL: h.DesktopImageURL, MobileImageURL: h.MobileImageURL, AltText: h.AltText, DestinationURL: h.DestinationURL, SortOrder: h.SortOrder, Status: h.Status}
}

func ToProductResponse(p *Product) ProductResponse {
	resp := ProductResponse{
		ID:               p.ID,
		CategoryID:       p.CategoryID,
		ProductCode:      p.ProductCode,
		Name:             p.Name,
		Slug:             p.Slug,
		Description:      p.Description,
		ShortDescription: p.ShortDescription, LongDescription: p.LongDescription,
		Fabric: p.Fabric, GSM: p.GSM, Fit: p.Fit, PrintMethod: p.PrintMethod,
		CareInstructions: p.CareInstructions, CountryOfOrigin: p.CountryOfOrigin,
		ContentSections: ToProductContentSectionResponses(p.ContentSections), Sales: ToProductSaleResponses(p.Sales),
		BasePrice:   p.BasePrice,
		IsFeatured:  p.IsFeatured,
		Status:      p.Status,
		SellingMode: p.SellingMode,
		CreatedAt:   p.CreatedAt,
		UpdatedAt:   p.UpdatedAt,
		Options:     p.Options,
	}
	for i := range p.Variants {
		resp.Variants = append(resp.Variants, ToVariantResponse(&p.Variants[i], p.BasePrice))
	}
	for i := range p.Images {
		resp.Images = append(resp.Images, ToProductImageResponse(&p.Images[i]))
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
		ID:                  v.ID,
		ProductID:           v.ProductID,
		SKU:                 v.SKU,
		CombinationKey:      v.CombinationKey,
		Size:                v.Size,
		ColorName:           v.ColorName,
		ColorHex:            v.ColorHex,
		TShirtType:          v.TShirtType,
		PriceOverride:       priceOverride,
		ShippingWeightGrams: v.ShippingWeightGrams,
		ResolvedPrice:       resolved,
		StockQuantity:       v.StockQuantity,
		AvailableStock:      v.AvailableStock(),
		Active:              v.Active,
		CreatedAt:           v.CreatedAt,
		UpdatedAt:           v.UpdatedAt,
		OptionValues:        v.OptionValues,
	}
}

func ToPublicProductResponse(p *Product) PublicProductResponse {
	resp := PublicProductResponse{
		Name:             p.Name,
		Slug:             p.Slug,
		Description:      p.Description,
		ShortDescription: p.ShortDescription, LongDescription: p.LongDescription,
		Fabric: p.Fabric, GSM: p.GSM, Fit: p.Fit, PrintMethod: p.PrintMethod,
		CareInstructions: p.CareInstructions, CountryOfOrigin: p.CountryOfOrigin,
		ContentSections: ToProductContentSectionResponses(p.ContentSections),
		BasePrice:       p.BasePrice,
		IsFeatured:      p.IsFeatured,
		SellingMode:     p.SellingMode,
		Availability:    availabilitySummary(p.Variants),
	}
	optionNamesByValueID := make(map[string]string)
	for _, opt := range p.Options {
		for _, val := range opt.Values {
			optionNamesByValueID[val.ID] = opt.Name
		}
	}
	for i := range p.Variants {
		if !p.Variants[i].Active {
			continue
		}
		variant := &p.Variants[i]
		if variant.Size == "" || variant.ColorName == "" {
			for _, val := range variant.OptionValues {
				optName := optionNamesByValueID[val.ID]
				if strings.EqualFold(optName, "size") {
					variant.Size = val.Label
				} else if strings.EqualFold(optName, "color") {
					variant.ColorName = val.Label
					variant.ColorHex = val.SwatchHex
				}
			}
		}
		resp.Variants = append(resp.Variants, ToPublicVariantResponse(variant, p.BasePrice, p.Sales, time.Now().UTC()))
	}
	for i := range p.Images {
		resp.Images = append(resp.Images, ToPublicProductImageResponse(&p.Images[i]))
	}
	return resp
}

func ToProductContentSectionResponse(section *ProductContentSection) ProductContentSectionResponse {
	return ProductContentSectionResponse{ID: section.ID, SectionType: section.SectionType, Title: section.Title, Body: section.Body, SortOrder: section.SortOrder}
}

func ToProductContentSectionResponses(sections []ProductContentSection) []ProductContentSectionResponse {
	responses := make([]ProductContentSectionResponse, len(sections))
	for i := range sections {
		responses[i] = ToProductContentSectionResponse(&sections[i])
	}
	return responses
}

func ToProductSaleResponse(sale *ProductSale) ProductSaleResponse {
	return ProductSaleResponse{ID: sale.ID, ProductID: sale.ProductID, VariantID: sale.VariantID, SalePrice: sale.SalePrice, Label: sale.Label, StartsAt: sale.StartsAt, EndsAt: sale.EndsAt, Active: sale.Active}
}

func ToProductSaleResponses(sales []ProductSale) []ProductSaleResponse {
	responses := make([]ProductSaleResponse, len(sales))
	for i := range sales {
		responses[i] = ToProductSaleResponse(&sales[i])
	}
	return responses
}

func ToPublicVariantResponse(v *ProductVariant, basePrice int, sales []ProductSale, at time.Time) PublicVariantResponse {
	resolved := basePrice
	if v.PriceOverride != nil {
		resolved = *v.PriceOverride
	}
	return PublicVariantResponse{
		ID:             v.ID,
		SKU:            v.SKU,
		CombinationKey: v.CombinationKey,
		Size:           v.Size,
		ColorName:      v.ColorName,
		ColorHex:       v.ColorHex,
		TShirtType:     v.TShirtType,
		ResolvedPrice:  resolved,
		Offer:          ResolveProductOffer(basePrice, v.PriceOverride, v.ID, at, sales),
		AvailableStock: v.AvailableStock(),
		OptionValues:   v.OptionValues,
	}
}

func ToPublicProductImageResponse(i *ProductImage) PublicProductImageResponse {
	return PublicProductImageResponse{
		URL:       i.URL,
		AltText:   i.AltText,
		ImageType: i.ImageType,
		SortOrder: i.SortOrder,
		IsPrimary: i.IsPrimary,
	}
}

func availabilitySummary(variants []ProductVariant) AvailabilitySummary {
	summary := AvailabilitySummary{}
	for i := range variants {
		if !variants[i].Active {
			continue
		}
		summary.VariantCount++
		available := variants[i].AvailableStock()
		summary.AvailableStockTotal += available
		if available > 0 {
			summary.AvailableVariantCount++
		}
	}
	summary.Available = summary.AvailableVariantCount > 0
	return summary
}

func ToProductImageResponse(i *ProductImage) ProductImageResponse {
	return ProductImageResponse{
		ID:        i.ID,
		ProductID: i.ProductID,
		ObjectKey: i.ObjectKey,
		URL:       i.URL,
		AltText:   i.AltText,
		ImageType: i.ImageType,
		SortOrder: i.SortOrder,
		IsPrimary: i.IsPrimary,
		CreatedAt: i.CreatedAt,
		UpdatedAt: i.UpdatedAt,
	}
}
