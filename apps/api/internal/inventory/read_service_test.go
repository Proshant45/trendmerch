package inventory

import (
	"context"
	"errors"
	"testing"
)

type fakeReadRepository struct {
	ReadRepository
	filter ReadFilter
	called bool
	rows   []ReconciliationRow
	err    error
}

func (r *fakeReadRepository) Variants(_ context.Context, f ReadFilter) (*Page[VariantRow], error) {
	r.called = true
	r.filter = f
	return &Page[VariantRow]{Page: f.Page, Limit: f.Limit}, r.err
}
func (r *fakeReadRepository) Movements(_ context.Context, f ReadFilter) (*Page[MovementRow], error) {
	r.called = true
	r.filter = f
	return &Page[MovementRow]{Page: f.Page, Limit: f.Limit}, r.err
}
func (r *fakeReadRepository) Reservations(_ context.Context, f ReadFilter) (*Page[ReservationRow], error) {
	r.called = true
	r.filter = f
	return &Page[ReservationRow]{Page: f.Page, Limit: f.Limit}, r.err
}
func (r *fakeReadRepository) Reconciliation(context.Context) ([]ReconciliationRow, error) {
	return r.rows, r.err
}

func TestReadServiceValidatesBeforeQuery(t *testing.T) {
	for _, tc := range []struct {
		name   string
		filter ReadFilter
		want   error
	}{
		{"reason", ReadFilter{Reason: "made_up"}, ErrInvalidReason},
		{"direction", ReadFilter{Direction: "sideways"}, ErrInvalidDirection},
		{"state", ReadFilter{State: "made_up"}, ErrInvalidReservationState},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := &fakeReadRepository{}
			svc := NewReadService(repo)
			var err error
			if tc.name == "state" {
				_, err = svc.Reservations(t.Context(), tc.filter)
			} else {
				_, err = svc.Movements(t.Context(), tc.filter)
			}
			if !errors.Is(err, tc.want) || repo.called {
				t.Fatalf("err=%v queried=%v", err, repo.called)
			}
		})
	}
}
func TestReadServiceNormalizesPaginationAndPreservesFilters(t *testing.T) {
	repo := &fakeReadRepository{}
	page, err := NewReadService(repo).Variants(t.Context(), ReadFilter{Page: -1, Limit: 101, Search: "cap", Active: "true", Stock: "low"})
	if err != nil || page.Page != 1 || page.Limit != 50 || repo.filter.Search != "cap" || repo.filter.Active != "true" || repo.filter.Stock != "low" {
		t.Fatalf("page=%+v filter=%+v err=%v", page, repo.filter, err)
	}
}
func TestReconciliationOnlyReturnsDiscrepancies(t *testing.T) {
	repo := &fakeReadRepository{rows: []ReconciliationRow{
		{VariantID: "balanced", CachedOnHand: 5, MovementOnHand: 5, CachedReserved: 2, ActiveReserved: 2},
		{VariantID: "missing-cache", MovementOnHand: 5},
		{VariantID: "reservation-drift", CachedReserved: 1, ActiveReserved: 2},
	}}
	rows, err := NewReadService(repo).Reconciliation(t.Context())
	if err != nil || len(rows) != 2 || rows[0].VariantID != "missing-cache" || rows[1].VariantID != "reservation-drift" {
		t.Fatalf("rows=%+v err=%v", rows, err)
	}
	repo.rows = nil
	rows, err = NewReadService(repo).Reconciliation(t.Context())
	if err != nil || rows == nil || len(rows) != 0 {
		t.Fatalf("expected empty JSON array, rows=%v err=%v", rows, err)
	}
	repo.err = errors.New("database unavailable")
	if _, err = NewReadService(repo).Reconciliation(t.Context()); !errors.Is(err, repo.err) {
		t.Fatalf("err=%v", err)
	}
}
