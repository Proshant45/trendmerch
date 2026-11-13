package siteops

import "testing"

func TestNormalizeSearchQuery(t *testing.T) {
	tests := map[string]string{
		"  Lifecycle   TEE ": "lifecycle tee",
		"বাংলা   টাইপ":       "বাংলা টাইপ",
		"Caps\nAnd\tBags":     "caps and bags",
	}
	for input, want := range tests {
		if got := normalizeSearchQuery(input); got != want {
			t.Errorf("normalizeSearchQuery(%q) = %q, want %q", input, got, want)
		}
	}
}
