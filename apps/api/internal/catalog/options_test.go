package catalog

import (
	"errors"
	"testing"
)

func TestBuildVariantCombinationsCreatesCartesianProduct(t *testing.T) {
	options := []ProductOption{
		{ID: "size", Values: []ProductOptionValue{{ID: "s", Label: "S"}, {ID: "m", Label: "M"}}},
		{ID: "color", Values: []ProductOptionValue{{ID: "black", Label: "Black"}, {ID: "white", Label: "White"}}},
	}

	combinations, err := BuildVariantCombinations(options, 100)
	if err != nil {
		t.Fatalf("build combinations: %v", err)
	}
	if len(combinations) != 4 {
		t.Fatalf("expected 4 combinations, got %d", len(combinations))
	}
	want := []string{"s:black", "s:white", "m:black", "m:white"}
	for i := range want {
		if combinations[i].Key != want[i] {
			t.Fatalf("combination %d: expected %q, got %q", i, want[i], combinations[i].Key)
		}
	}
}

func TestBuildVariantCombinationsCreatesDefaultAndEnforcesLimit(t *testing.T) {
	combinations, err := BuildVariantCombinations(nil, 100)
	if err != nil || len(combinations) != 1 || combinations[0].Key != "default" {
		t.Fatalf("expected one default combination, got %#v, %v", combinations, err)
	}

	values := make([]ProductOptionValue, 101)
	for i := range values {
		values[i] = ProductOptionValue{ID: string(rune(i + 1)), Label: "value"}
	}
	_, err = BuildVariantCombinations([]ProductOption{{ID: "large", Values: values}}, 100)
	if !errors.Is(err, ErrVariantLimitExceeded) {
		t.Fatalf("expected variant limit error, got %v", err)
	}
}
