package inventory

import "context"

type Store interface {
	ApplyMovement(context.Context, MovementCommand) (*Balance, error)
	Reserve(context.Context, ReserveCommand) (*Reservation, *Balance, error)
	Release(context.Context, ReservationCommand) (*Reservation, *Balance, error)
	Consume(context.Context, ReservationCommand) (*Reservation, *Balance, error)
	Reconcile(context.Context, string, string) (*Reconciliation, error)
}

type Service struct{ store Store }

func NewService(store Store) *Service { return &Service{store: store} }

func (s *Service) ApplyMovement(ctx context.Context, cmd MovementCommand) (*Balance, error) {
	if cmd.IdempotencyKey == "" {
		return nil, ErrIdempotencyKeyRequired
	}
	if cmd.QuantityDelta == 0 {
		return nil, ErrInvalidQuantity
	}
	if !validMovementReason(cmd.Reason) {
		return nil, ErrInvalidReason
	}
	if !validMovementDirection(cmd.Reason, cmd.QuantityDelta) {
		return nil, ErrInvalidQuantity
	}
	if requiresNote(cmd.Reason) && cmd.Note == "" {
		return nil, ErrNoteRequired
	}
	return s.store.ApplyMovement(ctx, cmd)
}

func validMovementDirection(reason string, quantity int) bool {
	switch reason {
	case MovementInitialStock, MovementRestock, MovementCorrectionIncrease, MovementReturnToStock:
		return quantity > 0
	case MovementCorrectionDecrease, MovementDispatch, MovementDamage, MovementLoss:
		return quantity < 0
	default:
		return false
	}
}

func (s *Service) Reserve(ctx context.Context, cmd ReserveCommand) (*Reservation, *Balance, error) {
	if cmd.IdempotencyKey == "" {
		return nil, nil, ErrIdempotencyKeyRequired
	}
	if cmd.Quantity <= 0 {
		return nil, nil, ErrInvalidQuantity
	}
	return s.store.Reserve(ctx, cmd)
}

func (s *Service) Release(ctx context.Context, cmd ReservationCommand) (*Reservation, *Balance, error) {
	if cmd.IdempotencyKey == "" {
		return nil, nil, ErrIdempotencyKeyRequired
	}
	return s.store.Release(ctx, cmd)
}

func (s *Service) Consume(ctx context.Context, cmd ReservationCommand) (*Reservation, *Balance, error) {
	if cmd.IdempotencyKey == "" {
		return nil, nil, ErrIdempotencyKeyRequired
	}
	return s.store.Consume(ctx, cmd)
}

func (s *Service) Reconcile(ctx context.Context, variantID, locationID string) (*Reconciliation, error) {
	return s.store.Reconcile(ctx, variantID, locationID)
}

func validMovementReason(reason string) bool {
	switch reason {
	case MovementInitialStock, MovementRestock, MovementCorrectionIncrease, MovementCorrectionDecrease, MovementDispatch, MovementReturnToStock, MovementDamage, MovementLoss:
		return true
	default:
		return false
	}
}

func requiresNote(reason string) bool {
	switch reason {
	case MovementCorrectionIncrease, MovementCorrectionDecrease, MovementDamage, MovementLoss:
		return true
	default:
		return false
	}
}
