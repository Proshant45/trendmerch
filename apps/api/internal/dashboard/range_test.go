package dashboard

import (
	"errors"
	"testing"
	"time"
)

func TestResolveRangeDefaultsToThirtyDhakaDays(t *testing.T) {
	snapshot := time.Date(2026, time.July, 30, 4, 15, 0, 0, time.UTC) // 10:15 in Dhaka

	got, err := ResolveRange("", "", "", snapshot)
	if err != nil {
		t.Fatal(err)
	}

	assertTime(t, got.CurrentStart, time.Date(2026, time.June, 30, 18, 0, 0, 0, time.UTC))
	assertTime(t, got.CurrentEnd, snapshot)
	assertTime(t, got.ComparisonStart, time.Date(2026, time.May, 31, 18, 0, 0, 0, time.UTC))
	assertTime(t, got.ComparisonEnd, time.Date(2026, time.June, 30, 4, 15, 0, 0, time.UTC))
	if got.Bucket != "day" || got.Key != Range30Days {
		t.Fatalf("unexpected range metadata: %#v", got)
	}
}

func TestResolveRangeUsesRollingTwentyFourHours(t *testing.T) {
	snapshot := time.Date(2026, time.July, 30, 4, 15, 0, 0, time.UTC)

	got, err := ResolveRange(Range24Hours, "", "", snapshot)
	if err != nil {
		t.Fatal(err)
	}

	assertTime(t, got.CurrentStart, snapshot.Add(-24*time.Hour))
	assertTime(t, got.ComparisonStart, snapshot.Add(-48*time.Hour))
	assertTime(t, got.ComparisonEnd, snapshot.Add(-24*time.Hour))
	if got.Bucket != "hour" {
		t.Fatalf("expected hourly buckets, got %q", got.Bucket)
	}
}

func TestResolveCustomRangeIsInclusiveAndCappedAtSnapshot(t *testing.T) {
	snapshot := time.Date(2026, time.July, 30, 4, 15, 0, 0, time.UTC)

	got, err := ResolveRange(RangeCustom, "2026-07-29", "2026-08-02", snapshot)
	if err != nil {
		t.Fatal(err)
	}

	assertTime(t, got.CurrentStart, time.Date(2026, time.July, 28, 18, 0, 0, 0, time.UTC))
	assertTime(t, got.CurrentEnd, snapshot)
	duration := got.CurrentEnd.Sub(got.CurrentStart)
	assertTime(t, got.ComparisonStart, got.CurrentStart.Add(-duration))
	assertTime(t, got.ComparisonEnd, got.CurrentStart)
}

func TestResolveRangeRejectsInvalidAndOversizedCustomRanges(t *testing.T) {
	snapshot := time.Date(2026, time.July, 30, 4, 15, 0, 0, time.UTC)
	cases := []struct {
		start string
		end   string
	}{
		{"", "2026-07-30"},
		{"2026-07-31", "2026-07-30"},
		{"2025-07-29", "2026-07-30"},
	}
	for _, test := range cases {
		_, err := ResolveRange(RangeCustom, test.start, test.end, snapshot)
		if !errors.Is(err, ErrInvalidRange) {
			t.Fatalf("expected invalid range for %q..%q, got %v", test.start, test.end, err)
		}
	}
}

func TestMetricChangeHandlesZeroPreviousValue(t *testing.T) {
	if got := metric(10, 0); got.ChangePercent != nil {
		t.Fatalf("expected no percentage for zero comparison, got %v", *got.ChangePercent)
	}
	got := metric(75, 50)
	if got.ChangePercent == nil || *got.ChangePercent != 50 {
		t.Fatalf("expected 50%% change, got %#v", got.ChangePercent)
	}
}

func assertTime(t *testing.T, got, want time.Time) {
	t.Helper()
	if !got.Equal(want) {
		t.Fatalf("got %s, want %s", got, want)
	}
}
