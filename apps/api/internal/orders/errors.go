package orders

import (
	"errors"

	"trendmerch-api/internal/apperr"
)

// Aliases to shared sentinel errors.
var (
	ErrOrderNotFound     = apperr.ErrNotFound
	ErrOrderItemNotFound = apperr.ErrNotFound
	ErrProductNotFound   = apperr.ErrNotFound
	ErrDuplicateOrderNum = apperr.ErrDuplicateRecord
)

// Orders-specific validation and transition errors.
var (
	ErrInvalidOrderStatus         = errors.New("invalid order status")
	ErrInvalidPaymentStatus       = errors.New("invalid payment status")
	ErrInvalidOrderTransition     = errors.New("invalid order status transition")
	ErrInvalidPaymentTransition   = errors.New("invalid payment status transition")
	ErrMixedFulfillmentTypes      = errors.New("order cannot mix ready stock and preorder items")
	ErrMixedDrops                 = errors.New("order preorder items must belong to the same drop campaign")
	ErrOrderNotModifiable         = errors.New("order can only be modified in pending_confirmation status")
	ErrInvalidPhoneNumber         = errors.New("invalid Bangladeshi phone number")
	ErrInsufficientStock          = errors.New("insufficient stock for reservation")
	ErrInvalidPricing             = errors.New("order calculations resulted in negative prices")
	ErrDropNotLive                = errors.New("associated drop is not in a live state for preorders")
	ErrPreorderVariantUnavailable = errors.New("variant is not selected for this live preorder drop")
	ErrInvalidPaymentPlan         = errors.New("invalid payment plan selection")
	ErrInvalidPaymentPlanForDrop  = errors.New("payment plan selection violates drop campaign payment rules")
	ErrPaymentMethodUnavailable   = errors.New("manual payment method is not currently available")
	ErrInvalidDeliveryZone        = errors.New("invalid delivery zone")
	ErrInvalidDistrict            = errors.New("district is required")
)
