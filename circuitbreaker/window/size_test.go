package window_test

import (
	"testing"
	"time"

	"github.com/stochastic-parrots/gofuse/circuitbreaker/window"
)

// TestBySize checks eviction, reuse and independent factory results.
func TestBySize(t *testing.T) {
	factory := window.BySize(2)
	w, other := factory(), factory()
	now := time.Now()
	w.Record(now, window.Success)
	w.Record(now, window.Failure)
	w.Record(now, window.Failure)
	if got := w.Counts(now); got != (window.Counts{Failures: 2}) {
		t.Fatalf("counts = %+v", got)
	}
	w.Record(now, window.Success)
	if got := w.Counts(now); got != (window.Counts{Successes: 1, Failures: 1}) {
		t.Fatalf("counts after evicting a failure = %+v", got)
	}
	if got := other.Counts(now); got != (window.Counts{}) {
		t.Fatalf("other counts = %+v", got)
	}
	w.Clear()
	w.Record(now, window.Success)
	if got := w.Counts(now); got != (window.Counts{Successes: 1}) {
		t.Fatalf("after clear = %+v", got)
	}
}

// TestBySize_InvalidSize checks invalid capacities.
func TestBySize_InvalidSize(t *testing.T) {
	tests := []struct {
		name string
		size int
	}{
		{name: "Zero", size: 0},
		{name: "Negative", size: -1},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Error("expected panic")
				}
			}()
			window.BySize(tc.size)
		})
	}
}
