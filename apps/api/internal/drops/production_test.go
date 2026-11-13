package drops

import (
	"encoding/json"
	"errors"
	"sync"
	"testing"

	"gorm.io/gorm/schema"
)

func TestProductionShortageResponseSerializesBothQuantities(t *testing.T) {
	data, err := json.Marshal(ProductionShortageResponse{Quantity: 7, ResolvedQuantity: 3})
	if err != nil {
		t.Fatal(err)
	}

	var payload map[string]any
	if err := json.Unmarshal(data, &payload); err != nil {
		t.Fatal(err)
	}
	if payload["quantity"] != float64(7) || payload["resolved_quantity"] != float64(3) {
		t.Fatalf("expected both shortage quantities, got %s", data)
	}
}

func TestProductionResponseNestedFieldsAreGORMIgnored(t *testing.T) {
	cache := &sync.Map{}
	if _, err := schema.Parse(&ProductionPlanItemResponse{}, cache, schema.NamingStrategy{}); err != nil {
		t.Fatalf("production plan item response should be scan-safe: %v", err)
	}
	if _, err := schema.Parse(&ProductionAllocationResponse{}, cache, schema.NamingStrategy{}); err != nil {
		t.Fatalf("production allocation response should be scan-safe: %v", err)
	}
}

func TestProductionRevisionAllowsQuantityAboveCommittedAllocations(t *testing.T) {
	if err := validateProductionRevisionQuantity(12, 10); err != nil {
		t.Fatalf("surplus production should be allowed: %v", err)
	}
	if err := validateProductionRevisionQuantity(9, 10); !errors.Is(err, ErrInvalidBatchQuantity) {
		t.Fatalf("quantity below committed allocations should be rejected, got %v", err)
	}
}

func TestProductionRevisionAllowsZeroQuantityItems(t *testing.T) {
	requested := map[string]int{}
	if err := recordProductionRevisionRequest(requested, BatchItemCommand{ProductionPlanItemID: "item-1", Quantity: 0}); err != nil {
		t.Fatalf("zero-demand plan items should be revisable: %v", err)
	}
}

func TestEvaluateProductionMinimum(t *testing.T) {
	tests := []struct {
		name      string
		confirmed int
		minimum   int
		override  bool
		decision  string
		eligible  bool
	}{
		{"minimum met", 10, 10, false, MinimumDecisionMet, true},
		{"above minimum", 12, 10, false, MinimumDecisionMet, true},
		{"below minimum rejected", 9, 10, false, MinimumDecisionBelowMinimum, false},
		{"below minimum approved", 9, 10, true, MinimumDecisionApprovedBelowMinimum, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			decision, eligible := evaluateProductionMinimum(tt.confirmed, tt.minimum, tt.override)
			if decision != tt.decision || eligible != tt.eligible {
				t.Fatalf("got %s/%v, want %s/%v", decision, eligible, tt.decision, tt.eligible)
			}
		})
	}
}
