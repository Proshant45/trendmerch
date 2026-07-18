package catalog

import (
	"errors"

	"trendmerch-api/internal/apperr"
)

// Aliases to shared sentinel errors.
var (
	ErrCategoryNotFound              = apperr.ErrNotFound
	ErrProductNotFound               = apperr.ErrNotFound
	ErrVariantNotFound               = apperr.ErrNotFound
	ErrProductImageNotFound          = apperr.ErrNotFound
	ErrHeroSlideNotFound             = apperr.ErrNotFound
	ErrProductSaleNotFound           = apperr.ErrNotFound
	ErrProductContentSectionNotFound = apperr.ErrNotFound
	ErrProductSpecificationNotFound  = apperr.ErrNotFound
	ErrStorefrontCollectionNotFound  = apperr.ErrNotFound
	ErrHomepageSectionNotFound       = apperr.ErrNotFound
	ErrDuplicateSlug                 = apperr.ErrDuplicateRecord
	ErrDuplicateVariant              = apperr.ErrDuplicateRecord
	ErrDuplicateImageObject          = apperr.ErrDuplicateRecord
	ErrDuplicateProductSpecification = apperr.ErrDuplicateRecord
)

// Catalog-specific errors.
var (
	ErrInvalidStatus                  = errors.New("invalid status")
	ErrCategoryCycle                  = errors.New("category hierarchy cycle")
	ErrVariantLimitExceeded           = errors.New("variant generation limit exceeded")
	ErrOptionHasNoValues              = errors.New("product option has no active values")
	ErrInvalidProductOption           = errors.New("invalid product option")
	ErrInvalidOptionValue             = errors.New("invalid product option value")
	ErrProductNotActivatable          = errors.New("product does not satisfy activation requirements")
	ErrInvalidPrice                   = errors.New("invalid price")
	ErrInvalidShippingWeight          = errors.New("invalid shipping weight")
	ErrInsufficientStock              = errors.New("insufficient stock")
	ErrCategoryHasProducts            = errors.New("category has products")
	ErrInvalidProductImageType        = errors.New("invalid product image type")
	ErrInvalidImageContentType        = errors.New("invalid image content type")
	ErrInvalidImageContentLength      = errors.New("invalid image content length")
	ErrInvalidImageObjectKey          = errors.New("invalid image object key")
	ErrImageStorageNotConfigured      = errors.New("image storage is not configured")
	ErrProductOptionMigrationRequired = errors.New("product has orders or active reservations; option axes require explicit migration")
	ErrLastActiveVariant              = errors.New("an active product must retain at least one active variant")
	ErrHeroSlideNotActivatable        = errors.New("hero slide does not satisfy activation requirements")
	ErrInvalidDestinationURL          = errors.New("destination_url must be a safe internal path")
	ErrInvalidSortOrder               = errors.New("sort_order must be non-negative")
	ErrInvalidProductContent          = errors.New("invalid product content")
	ErrInvalidProductSpecification    = errors.New("invalid product specification")
	ErrInvalidProductSale             = errors.New("invalid product sale")
	ErrOverlappingProductSale         = errors.New("product sale overlaps an existing sale")
	ErrDropCatalogCommitted           = errors.New("product or variant is committed to a scheduled or live drop")
	ErrInvalidSellingMode             = errors.New("invalid selling mode")
	ErrReadyStockUnavailable          = errors.New("product needs active inventory before ready-stock publication")
	ErrInvalidStorefrontCollection    = errors.New("invalid storefront collection")
	ErrInvalidHomepageSection         = errors.New("invalid homepage section")
	ErrCollectionProductIneligible    = errors.New("collection products must be non-archived ready-stock products")
	ErrCollectionSlugImmutable        = errors.New("collection slug cannot change after publication")
)
