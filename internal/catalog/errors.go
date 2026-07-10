package catalog

import (
	"errors"

	"trendmerch-api/internal/apperr"
)

// Aliases to shared sentinel errors.
var (
	ErrCategoryNotFound     = apperr.ErrNotFound
	ErrProductNotFound      = apperr.ErrNotFound
	ErrVariantNotFound      = apperr.ErrNotFound
	ErrProductImageNotFound = apperr.ErrNotFound
	ErrDuplicateSlug        = apperr.ErrDuplicateRecord
	ErrDuplicateVariant     = apperr.ErrDuplicateRecord
	ErrDuplicateImageObject = apperr.ErrDuplicateRecord
)

// Catalog-specific errors.
var (
	ErrInvalidStatus             = errors.New("invalid status")
	ErrInvalidPrice              = errors.New("invalid price")
	ErrInsufficientStock         = errors.New("insufficient stock")
	ErrCategoryHasProducts       = errors.New("category has products")
	ErrInvalidTShirtType         = errors.New("invalid tshirt type")
	ErrInvalidProductImageType   = errors.New("invalid product image type")
	ErrInvalidImageContentType   = errors.New("invalid image content type")
	ErrInvalidImageContentLength = errors.New("invalid image content length")
	ErrInvalidImageObjectKey     = errors.New("invalid image object key")
	ErrImageStorageNotConfigured = errors.New("image storage is not configured")
)
