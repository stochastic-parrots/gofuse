package window

import (
	"math"
	"time"

	"github.com/stochastic-parrots/gollections/ring"
)

// ByTimeBuckets returns a factory for bounded windows with count consecutive
// time buckets.
// Each bucket spans width. Outcomes expire together at a bucket boundary, so
// retention ranges from just over (count-1)*width to count*width. Buckets are
// anchored to the first outcome recorded after creation or Clear.
// If the elapsed time since the current bucket start exceeds the maximum
// time.Duration, all buckets expire and the next recorded outcome sets a new
// anchor.
//
// It panics if width or count is nonpositive or if their product exceeds the
// maximum time.Duration.
func ByTimeBuckets(width time.Duration, count int) Factory {
	if width <= 0 || count <= 0 || uint64(count) > uint64(math.MaxInt64)/uint64(width) {
		panic("window: invalid bucket dimensions")
	}
	return func() Window {
		return &bucketWindow{width: width, buckets: ring.NewArray[Counts](count)}
	}
}

// bucketWindow holds partial aggregates in chronological circular buckets.
type bucketWindow struct {
	width       time.Duration
	buckets     *ring.ArrayRing[Counts]
	bucketStart time.Time
	initialized bool
	totals      Counts
}

// advance removes expired buckets and ensures a bucket contains now.
func (w *bucketWindow) advance(now time.Time) {
	if !w.initialized {
		w.bucketStart = now
		w.initialized = true
		w.buckets.Push(Counts{})
		return
	}
	elapsed := now.Sub(w.bucketStart)
	if elapsed == time.Duration(math.MaxInt64) && now.After(w.bucketStart.Add(elapsed)) {
		w.Clear()
		return
	}
	steps := elapsed / w.width
	if steps <= 0 {
		return
	}
	if steps >= time.Duration(w.buckets.Cap()) {
		w.buckets.Clear()
		w.buckets.Push(Counts{})
		w.totals = Counts{}
	} else {
		for range int(steps) {
			if expired, overwritten := w.buckets.Push(Counts{}); overwritten {
				w.totals.Successes -= expired.Successes
				w.totals.Failures -= expired.Failures
			}
		}
	}
	w.bucketStart = now.Add(-(elapsed % w.width))
}

// Record adds an outcome to the current bucket.
func (w *bucketWindow) Record(at time.Time, outcome Outcome) {
	w.advance(at)
	if !w.initialized {
		w.advance(at)
	}
	current, _ := w.buckets.Newest()
	if outcome == Success {
		current.Successes++
		w.totals.Successes++
	} else {
		current.Failures++
		w.totals.Failures++
	}
	w.buckets.Overwrite(current)
}

// Counts advances the window and returns its current totals.
func (w *bucketWindow) Counts(now time.Time) Counts {
	if w.initialized {
		w.advance(now)
	}
	return w.totals
}

// Clear resets all buckets and their time anchor.
func (w *bucketWindow) Clear() {
	w.buckets.Clear()
	w.bucketStart = time.Time{}
	w.initialized = false
	w.totals = Counts{}
}
