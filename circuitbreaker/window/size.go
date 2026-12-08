package window

import (
	"time"

	"github.com/stochastic-parrots/gollections/ring"
)

// BySize returns a factory for windows that retain the latest size recorded
// outcomes in completion order. It panics if size is not positive.
func BySize(size int) Factory {
	if size <= 0 {
		panic("window: size must be positive")
	}
	return func() Window {
		return &sizeWindow{values: ring.NewArray[Outcome](size)}
	}
}

// sizeWindow retains outcomes in completion order with a fixed limit.
type sizeWindow struct {
	values *ring.ArrayRing[Outcome]
	counts Counts
}

// Record removes the oldest outcome when the window is full.
func (w *sizeWindow) Record(_ time.Time, outcome Outcome) {
	if oldest, overwritten := w.values.Push(outcome); overwritten {
		if oldest == Success {
			w.counts.Successes--
		} else {
			w.counts.Failures--
		}
	}
	if outcome == Success {
		w.counts.Successes++
	} else {
		w.counts.Failures++
	}
}

// Counts returns the retained outcome totals.
func (w *sizeWindow) Counts(_ time.Time) Counts { return w.counts }

// Clear removes all outcomes while retaining the buffer.
func (w *sizeWindow) Clear() {
	w.values.Clear()
	w.counts = Counts{}
}
