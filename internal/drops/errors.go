package drops

import (
	"errors"

	"trendmerch-api/internal/apperr"
)

// Aliases to shared sentinel errors.
var (
	ErrDropNotFound         = apperr.ErrNotFound
	ErrDropProductNotFound  = apperr.ErrNotFound
	ErrProductNotFound      = apperr.ErrNotFound
	ErrDuplicateDropCode    = apperr.ErrDuplicateRecord
	ErrDuplicateDropSlug    = apperr.ErrDuplicateRecord
	ErrDuplicateDropProduct = apperr.ErrDuplicateRecord
	ErrDropVariantNotFound  = apperr.ErrNotFound
	ErrDuplicateDropVariant = apperr.ErrDuplicateRecord
)

// Drops-specific errors.
var (
	ErrInvalidDropStatus                   = errors.New("invalid drop status")
	ErrInvalidStatusTransition             = errors.New("invalid status transition")
	ErrInvalidPaymentRule                  = errors.New("invalid payment rule")
	ErrInvalidPrice                        = errors.New("invalid price")
	ErrDropNotModifiable                   = errors.New("drop is not modifiable")
	ErrDropProductNotModifiable            = errors.New("drop product is not modifiable in current drop status")
	ErrTransitionRequiresDates             = errors.New("status transition requires starts_at and/or closes_at to be set")
	ErrTransitionRequiresProducts          = errors.New("status transition requires at least one product in the drop")
	ErrClosesAtBeforeStartsAt              = errors.New("closes_at must be after starts_at")
	ErrEstimatedDeliveryEndBeforeStart     = errors.New("estimated_delivery_end must be on or after estimated_delivery_start")
	ErrTransitionRequiresDeliveryWindow    = errors.New("status transition requires an estimated delivery window")
	ErrTransitionRequiresVariants          = errors.New("each drop product requires at least one selected variant")
	ErrTransitionRequiresProductionMinimum = errors.New("each drop product requires a positive production minimum")
	ErrProductNotStorefrontReady           = errors.New("selected product is not storefront-ready")
	ErrVariantNotInProduct                 = errors.New("variant does not belong to drop product")
	ErrVariantNotActive                    = errors.New("selected variant is not active")
	ErrInvalidRequiredAdvance              = errors.New("required advance must be between zero and preorder price")
	ErrOverlappingDropWindow               = errors.New("product already belongs to an overlapping scheduled or live drop")
	ErrIdempotencyKeyRequired              = errors.New("idempotency key is required")
	ErrIdempotencyConflict                 = errors.New("idempotency key conflicts with an earlier command")
	ErrDropWindowStillOpen                 = errors.New("drop sales window is still open")
	ErrDropWindowNotStarted                = errors.New("drop sales window has not started")
	ErrReasonRequired                      = errors.New("reason is required")
	ErrLegacyLifecycle                     = errors.New("legacy drop must be reconciled before lifecycle commands")
)
