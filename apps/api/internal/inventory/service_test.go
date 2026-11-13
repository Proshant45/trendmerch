package inventory

import (
	"context"
	"errors"
	"testing"
)

type recordingStore struct {
	movementCalls int
	balance       Balance
}

func (s *recordingStore) ApplyMovement(context.Context, MovementCommand) (*Balance, error) {
	s.movementCalls++
	return &s.balance, nil
}
func (s *recordingStore) Reserve(context.Context, ReserveCommand) (*Reservation, *Balance, error) {
	return &Reservation{}, &s.balance, nil
}
func (s *recordingStore) Release(context.Context, ReservationCommand) (*Reservation, *Balance, error) {
	return &Reservation{}, &s.balance, nil
}
func (s *recordingStore) Consume(context.Context, ReservationCommand) (*Reservation, *Balance, error) {
	return &Reservation{}, &s.balance, nil
}
func (s *recordingStore) Reconcile(context.Context, string, string) (*Reconciliation, error) {
	return &Reconciliation{}, nil
}

func TestCorrectionMovementRequiresExplanation(t *testing.T) {
	store := &recordingStore{}
	service := NewService(store)
	_, err := service.ApplyMovement(t.Context(), MovementCommand{QuantityDelta: -1, Reason: MovementCorrectionDecrease, IdempotencyKey: "correction-1"})
	if !errors.Is(err, ErrNoteRequired) {
		t.Fatalf("expected note-required error, got %v", err)
	}
	if store.movementCalls != 0 {
		t.Fatalf("invalid movement reached store")
	}
}

func TestBalanceSurfacesTruthfulReservationShortage(t *testing.T) {
	balance := Balance{OnHandQuantity: 2, ReservedQuantity: 3}
	if balance.AvailableQuantity() != 0 {
		t.Fatalf("expected no available stock")
	}
	if !balance.HasShortage() {
		t.Fatalf("expected reservation shortage")
	}
}

func TestMovementReasonRequiresCorrectDirection(t *testing.T) {
	store := &recordingStore{}
	service := NewService(store)
	for _, command := range []MovementCommand{
		{QuantityDelta: -1, Reason: MovementRestock, IdempotencyKey: "negative-restock"},
		{QuantityDelta: 1, Reason: MovementDamage, Note: "damaged", IdempotencyKey: "positive-damage"},
	} {
		if _, err := service.ApplyMovement(t.Context(), command); !errors.Is(err, ErrInvalidQuantity) {
			t.Fatalf("expected invalid direction for %s, got %v", command.Reason, err)
		}
	}
	if store.movementCalls != 0 {
		t.Fatal("invalid movement reached store")
	}
}
