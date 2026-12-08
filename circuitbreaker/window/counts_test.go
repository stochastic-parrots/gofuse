package window

import (
	"math"
	"testing"
	"time"
)

// TestByTimeBuckets_LargeCounts verifies counts beyond uint32 and expiration.
func TestByTimeBuckets_LargeCounts(t *testing.T) {
	w := ByTimeBuckets(time.Second, 2)().(*bucketWindow)
	start := time.Unix(0, 0)
	w.Record(start, Success)
	counts := Counts{Successes: math.MaxUint32}
	w.buckets.Overwrite(counts)
	w.totals = counts
	w.Record(start, Success)
	w.Record(start.Add(time.Second), Failure)
	if got := w.Counts(start.Add(time.Second)); got != (Counts{Successes: 1 << 32, Failures: 1}) {
		t.Fatalf("counts = %+v", got)
	}
	if got := w.Counts(start.Add(2 * time.Second)); got != (Counts{Failures: 1}) {
		t.Fatalf("counts after expiration = %+v", got)
	}
}
