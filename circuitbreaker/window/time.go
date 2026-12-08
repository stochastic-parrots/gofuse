package window

import (
	"time"

	"github.com/stochastic-parrots/gollections/deque"
)

// ByTime returns a factory for exact windows that retain outcomes in
// (now-duration, now] at the time of a query. Buffer capacity grows with the
// number of outcomes held at once and is retained for reuse, including
// after Clear. It panics if duration is not positive.
func ByTime(duration time.Duration) Factory {
	if duration <= 0 {
		panic("window: duration must be positive")
	}
	return func() Window {
		return &timeWindow{duration: duration, values: deque.NewArray[timedOutcome](0)}
	}
}

// timedOutcome records an outcome and its completion time.
type timedOutcome struct {
	at      time.Time
	outcome Outcome
}

// timeWindow retains outcomes in a queue ordered by completion time.
type timeWindow struct {
	duration time.Duration
	values   *deque.ArrayDeque[timedOutcome]
	counts   Counts
}

// expire removes outcomes at or before the lower boundary of the window.
func (w *timeWindow) expire(now time.Time) {
	cutoff := now.Add(-w.duration)
	for {
		item, ok := w.values.Front()
		if !ok || item.at.After(cutoff) {
			return
		}
		w.values.Shift()
		if item.outcome == Success {
			w.counts.Successes--
		} else {
			w.counts.Failures--
		}
	}
}

// Record expires old entries and appends an outcome.
func (w *timeWindow) Record(at time.Time, outcome Outcome) {
	w.expire(at)
	w.values.Append(timedOutcome{at: at, outcome: outcome})
	if outcome == Success {
		w.counts.Successes++
	} else {
		w.counts.Failures++
	}
}

// Counts expires old entries and returns the remaining totals.
func (w *timeWindow) Counts(now time.Time) Counts {
	w.expire(now)
	return w.counts
}

// Clear removes all outcomes while retaining allocated storage.
func (w *timeWindow) Clear() {
	w.values.Clear()
	w.counts = Counts{}
}
