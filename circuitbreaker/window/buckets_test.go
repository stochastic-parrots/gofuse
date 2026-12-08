package window_test

import (
	"fmt"
	"math"
	"testing"
	"time"

	"github.com/stochastic-parrots/gofuse/circuitbreaker/window"
)

// TestByTimeBuckets_SaturatedElapsed reanchors after an unrepresentable jump.
func TestByTimeBuckets_SaturatedElapsed(t *testing.T) {
	start := time.Unix(0, 0)
	jump := start.Add(time.Duration(math.MaxInt64)).Add(time.Nanosecond)
	for _, queryFirst := range []bool{false, true} {
		t.Run(fmt.Sprintf("QueryFirst%t", queryFirst), func(t *testing.T) {
			w := window.ByTimeBuckets(3*time.Second, 2)()
			w.Record(start, window.Failure)
			if queryFirst {
				if got := w.Counts(jump); got != (window.Counts{}) {
					t.Fatalf("counts after jump = %+v", got)
				}
			}
			w.Record(jump, window.Success)
			if got := w.Counts(jump.Add(5*time.Second + 999*time.Millisecond)); got != (window.Counts{Successes: 1}) {
				t.Fatalf("counts before expiration = %+v", got)
			}
			if got := w.Counts(jump.Add(6 * time.Second)); got != (window.Counts{}) {
				t.Fatalf("counts at expiration = %+v", got)
			}
		})
	}
}

// TestByTimeBuckets checks aggregation, expiration and large time jumps.
func TestByTimeBuckets(t *testing.T) {
	factory := window.ByTimeBuckets(time.Second, 3)
	w, other := factory(), factory()
	start := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	w.Record(start, window.Success)
	w.Record(start.Add(500*time.Millisecond), window.Failure)
	w.Record(start.Add(time.Second), window.Success)
	if got := w.Counts(start.Add(3*time.Second - time.Nanosecond)); got != (window.Counts{Successes: 2, Failures: 1}) {
		t.Fatalf("before expiration = %+v", got)
	}
	if got := w.Counts(start.Add(3 * time.Second)); got != (window.Counts{Successes: 1}) {
		t.Fatalf("at expiration = %+v", got)
	}
	w.Record(start.Add(3*time.Second), window.Failure)
	if got := w.Counts(start.Add(10 * time.Second)); got != (window.Counts{}) {
		t.Fatalf("after gap = %+v", got)
	}
	w.Record(start.Add(10*time.Second), window.Success)
	if got := other.Counts(start.Add(10 * time.Second)); got != (window.Counts{}) {
		t.Fatalf("other window = %+v", got)
	}
	w.Clear()
	w.Record(start.Add(11*time.Second), window.Failure)
	if got := w.Counts(start.Add(11 * time.Second)); got != (window.Counts{Failures: 1}) {
		t.Fatalf("after clear = %+v", got)
	}
}

// TestByTimeBuckets_SingleBucket checks updates and expiration at capacity one.
func TestByTimeBuckets_SingleBucket(t *testing.T) {
	w := window.ByTimeBuckets(time.Second, 1)()
	start := time.Unix(0, 0)
	w.Record(start, window.Success)
	w.Record(start.Add(500*time.Millisecond), window.Failure)
	if got := w.Counts(start.Add(time.Second - time.Nanosecond)); got != (window.Counts{Successes: 1, Failures: 1}) {
		t.Fatalf("before expiration = %+v", got)
	}
	end := start.Add(time.Second)
	w.Record(end, window.Success)
	if got := w.Counts(end); got != (window.Counts{Successes: 1}) {
		t.Fatalf("after rotation = %+v", got)
	}
}

// TestByTimeBuckets_InvalidDimensions checks invalid durations and counts.
func TestByTimeBuckets_InvalidDimensions(t *testing.T) {
	for _, tt := range []struct {
		name  string
		width time.Duration
		count int
	}{
		{"ZeroWidth", 0, 1}, {"NegativeWidth", -1, 1}, {"ZeroCount", time.Second, 0}, {"NegativeCount", time.Second, -1}, {"Overflow", time.Duration(1 << 62), 2},
	} {
		t.Run(tt.name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Error("expected panic")
				}
			}()
			window.ByTimeBuckets(tt.width, tt.count)
		})
	}
}
