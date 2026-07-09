package drops

import (
	"errors"

	"trendmerch-api/internal/apperr"
)

// Aliases to shared sentinel errors.
var (
	ErrDropNotFound        = apperr.ErrNotFound
	ErrDropProductNotFound = apperr.ErrNotFound
	ErrProductNotFound     = apperr.ErrNotFound
	ErrDuplicateDropCode   = apperr.ErrDuplicateRecord
	ErrDuplicateDropSlug   = apperr.ErrDuplicateRecord
	ErrDuplicateDropProduct = apperr.ErrDuplicateRecord
)

// Drops-specific errors.
var (
	ErrInvalidDropStatus        = errors.New("invalid drop status")
	ErrInvalidStatusTransition  = errors.New("invalid status transition")
	ErrInvalidPaymentRule       = errors.New("invalid payment rule")
	ErrInvalidPrice             = errors.New("invalid price")
	ErrDropNotModifiable        = errors.New("drop is not modifiable")
	ErrDropProductNotModifiable = errors.New("drop product is not modifiable in current drop status")
	ErrTransitionRequiresDates  = errors.New("status transition requires starts_at and/or closes_at to be set")
	ErrTransitionRequiresProducts = errors.New("status transition requires at least one product in the drop")
	ErrClosesAtBeforeStartsAt          = errors.New("closes_at must be after starts_at")
	ErrEstimatedDeliveryEndBeforeStart = errors.New("estimated_delivery_end must be on or after estimated_delivery_start")
)
