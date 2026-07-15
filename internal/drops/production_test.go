package drops

import "testing"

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
