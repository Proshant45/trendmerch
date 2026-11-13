package inventory

import (
	"context"
	"errors"
)

var (
	ErrInvalidDirection        = errors.New("invalid inventory movement direction")
	ErrInvalidReservationState = errors.New("invalid stock reservation state")
)

type ReadService struct{ repo ReadRepository }

func NewReadService(repo ReadRepository) *ReadService { return &ReadService{repo: repo} }

func normalizeReadFilter(filter ReadFilter) ReadFilter {
	if filter.Page < 1 {
		filter.Page = 1
	}
	if filter.Limit < 1 || filter.Limit > 100 {
		filter.Limit = 50
	}
	return filter
}

func (s *ReadService) Variants(ctx context.Context, filter ReadFilter) (*Page[VariantRow], error) {
	return s.repo.Variants(ctx, normalizeReadFilter(filter))
}
func (s *ReadService) Movements(ctx context.Context, filter ReadFilter) (*Page[MovementRow], error) {
	if filter.Reason != "" && !validMovementReason(filter.Reason) {
		return nil, ErrInvalidReason
	}
	if filter.Direction != "" && filter.Direction != "in" && filter.Direction != "out" {
		return nil, ErrInvalidDirection
	}
	return s.repo.Movements(ctx, normalizeReadFilter(filter))
}
func (s *ReadService) Reservations(ctx context.Context, filter ReadFilter) (*Page[ReservationRow], error) {
	if filter.State != "" && filter.State != ReservationActive && filter.State != ReservationReleased && filter.State != ReservationConsumed {
		return nil, ErrInvalidReservationState
	}
	return s.repo.Reservations(ctx, normalizeReadFilter(filter))
}
func (s *ReadService) Reconciliation(ctx context.Context) ([]ReconciliationRow, error) {
	rows, err := s.repo.Reconciliation(ctx)
	if err != nil {
		return nil, err
	}
	discrepancies := make([]ReconciliationRow, 0)
	for _, row := range rows {
		if row.CachedOnHand != row.MovementOnHand || row.CachedReserved != row.ActiveReserved {
			discrepancies = append(discrepancies, row)
		}
	}
	return discrepancies, nil
}
