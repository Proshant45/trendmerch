package drops

import (
	"context"
	"testing"
	"time"
)

type fakeLifecycleStore struct {
	commands []LifecycleCommand
}

func (s *fakeLifecycleStore) RestoreReadyStock(context.Context, string, string, string, LifecycleActor) error {
	return nil
}

func (s *fakeLifecycleStore) ApplyLifecycleCommand(_ context.Context, cmd LifecycleCommand) (*Drop, error) {
	s.commands = append(s.commands, cmd)
	copy := cmd.Drop
	copy.Status = cmd.ToStatus
	return &copy, nil
}

func TestScheduleMaterializesCommercialTerms(t *testing.T) {
	repo, products := readyDropFixture(t)
	store := &fakeLifecycleStore{}
	lifecycle := NewLifecycleService(repo, products, store)

	result, err := lifecycle.Schedule(t.Context(), "drop-ready", "schedule-1", LifecycleActor{Type: "admin", ID: "admin-1"})
	if err != nil {
		t.Fatalf("schedule drop: %v", err)
	}
	if result.Status != DropStatusScheduled {
		t.Fatalf("expected scheduled, got %s", result.Status)
	}
	if len(store.commands) != 1 || store.commands[0].Terms == nil {
		t.Fatal("expected one command with materialized terms")
	}
	terms := store.commands[0].Terms
	if terms.Version != 1 || len(terms.Products) != 1 || len(terms.Products[0].Variants) != 1 {
		t.Fatalf("unexpected terms: %#v", terms)
	}
	if terms.Products[0].Variants[0].RequiredAdvance != 25000 {
		t.Fatalf("expected snapshotted advance, got %d", terms.Products[0].Variants[0].RequiredAdvance)
	}
}

func TestLifecycleCommandsRequireIdempotencyKey(t *testing.T) {
	repo, products := readyDropFixture(t)
	lifecycle := NewLifecycleService(repo, products, &fakeLifecycleStore{})

	_, err := lifecycle.Schedule(t.Context(), "drop-ready", "", LifecycleActor{Type: "admin", ID: "admin-1"})
	if err != ErrIdempotencyKeyRequired {
		t.Fatalf("expected idempotency error, got %v", err)
	}
}

func TestCloseRejectsDropBeforeSalesWindowEnds(t *testing.T) {
	repo, products := readyDropFixture(t)
	repo.drops["drop-ready"].Status = DropStatusLive
	lifecycle := NewLifecycleService(repo, products, &fakeLifecycleStore{})

	_, err := lifecycle.CloseDue(t.Context(), "drop-ready", time.Now().UTC().Add(-time.Minute))
	if err != ErrDropWindowStillOpen {
		t.Fatalf("expected open-window error, got %v", err)
	}
}

func readyDropFixture(t *testing.T) (*fakeRepository, *fakeProductReader) {
	t.Helper()
	repo := newFakeRepository()
	products := newFakeProductReader()
	starts := time.Now().UTC().Add(time.Hour)
	closes := starts.Add(48 * time.Hour)
	deliveryStart := closes.Add(7 * 24 * time.Hour)
	deliveryEnd := deliveryStart.Add(3 * 24 * time.Hour)
	minimum := 10
	repo.drops["drop-ready"] = &Drop{ID: "drop-ready", Status: DropStatusDraft, StartsAt: &starts, ClosesAt: &closes, EstimatedDeliveryStart: &deliveryStart, EstimatedDeliveryEnd: &deliveryEnd, PaymentRule: PaymentRuleAdvanceRequired}
	repo.dropProducts["dp-1"] = &DropProduct{ID: "dp-1", DropID: "drop-ready", ProductID: "product-1", ProductionMinimum: &minimum}
	repo.dropVariants["dv-1"] = &DropVariant{ID: "dv-1", DropProductID: "dp-1", VariantID: "variant-1", PreorderPrice: 50000, RequiredAdvance: 25000}
	products.products["product-1"] = &ProductSummary{ID: "product-1", Name: "Shirt", Status: "active"}
	products.variants["variant-1"] = &VariantSummary{ID: "variant-1", ProductID: "product-1", SKU: "SHIRT-M", Active: true}
	return repo, products
}
