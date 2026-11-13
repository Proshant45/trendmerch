package inventory

import "errors"

var (
	ErrInvalidQuantity        = errors.New("invalid inventory quantity")
	ErrInvalidReason          = errors.New("invalid inventory movement reason")
	ErrNoteRequired           = errors.New("inventory movement note required")
	ErrInsufficientOnHand     = errors.New("insufficient on-hand stock")
	ErrInsufficientAvailable  = errors.New("insufficient available stock")
	ErrReservationNotActive   = errors.New("stock reservation is not active")
	ErrIdempotencyConflict    = errors.New("idempotency key reused with different command")
	ErrIdempotencyKeyRequired = errors.New("idempotency key is required")
	ErrInitialStockAlreadySet = errors.New("initial stock has already been recorded")
)
