package catalog

import (
	"errors"

	"trendmerch-api/internal/apperr"
)

// Aliases to shared sentinel errors.
var (
	ErrCategoryNotFound = apperr.ErrNotFound
	ErrProductNotFound  = apperr.ErrNotFound
	ErrVariantNotFound  = apperr.ErrNotFound
	ErrDuplicateSlug    = apperr.ErrDuplicateRecord
	ErrDuplicateVariant = apperr.ErrDuplicateRecord
)

// Catalog-specific errors.
var (
	ErrInvalidStatus     = errors.New("invalid status")
	ErrInvalidPrice      = errors.New("invalid price")
	ErrCategoryHasProducts = errors.New("category has products")
	ErrInvalidTShirtType = errors.New("invalid tshirt type")
)
