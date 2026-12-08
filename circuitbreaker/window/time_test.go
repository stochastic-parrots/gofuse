package window_test

import (
	"testing"
	"time"

	"github.com/stochastic-parrots/gofuse/circuitbreaker/window"
)

// TestByTime checks the exact expiration boundary and queue reuse.
func TestByTime(t *testing.T) {
	w := window.ByTime(10 * time.Second)()
	start := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	w.Record(start, window.Success)
	w.Record(start.Add(time.Second), window.Failure)
	if got := w.Counts(start.Add(10*time.Second - time.Nanosecond)); got != (window.Counts{Successes: 1, Failures: 1}) {
		t.Fatalf("before boundary = %+v", got)
	}
	if got := w.Counts(start.Add(10 * time.Second)); got != (window.Counts{Failures: 1}) {
		t.Fatalf("at boundary = %+v", got)
	}
	w.Record(start.Add(11*time.Second), window.Success)
	if got := w.Counts(start.Add(11 * time.Second)); got != (window.Counts{Successes: 1}) {
		t.Fatalf("after append = %+v", got)
	}
	w.Clear()
	if got := w.Counts(start.Add(11 * time.Second)); got != (window.Counts{}) {
		t.Fatalf("after clear = %+v", got)
	}
}

// TestByTime_InvalidDuration checks that a nonpositive duration is rejected.
func TestByTime_InvalidDuration(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("expected panic")
		}
	}()
	window.ByTime(0)
}
