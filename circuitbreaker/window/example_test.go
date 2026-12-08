package window_test

import (
	"fmt"
	"time"

	"github.com/stochastic-parrots/gofuse/circuitbreaker/window"
)

// Example compares exact expiration with expiration at a bucket boundary.
func Example() {
	exact := window.ByTime(3 * time.Second)()
	buckets := window.ByTimeBuckets(time.Second, 3)()
	start := time.Unix(0, 0)

	for _, w := range []window.Window{exact, buckets} {
		w.Record(start, window.Success)
		w.Record(start.Add(900*time.Millisecond), window.Failure)
	}
	for _, elapsed := range []time.Duration{3 * time.Second, 3900 * time.Millisecond} {
		now := start.Add(elapsed)
		fmt.Printf("%s exact failures=%d bucket failures=%d\n",
			elapsed, exact.Counts(now).Failures, buckets.Counts(now).Failures)
	}

	// Output:
	// 3s exact failures=1 bucket failures=0
	// 3.9s exact failures=0 bucket failures=0
}

// ExampleBySize shows how a new outcome evicts the oldest retained outcome.
func ExampleBySize() {
	w := window.BySize(2)()
	at := time.Unix(0, 0)
	w.Record(at, window.Failure)
	w.Record(at, window.Success)
	w.Record(at, window.Success)

	counts := w.Counts(at)
	fmt.Printf("%d successes, %d failures\n", counts.Successes, counts.Failures)
	// Output: 2 successes, 0 failures
}

// ExampleByTime shows that an outcome expires when it reaches the window age.
func ExampleByTime() {
	w := window.ByTime(2 * time.Second)()
	start := time.Unix(0, 0)
	w.Record(start, window.Success)
	w.Record(start.Add(time.Second), window.Failure)

	counts := w.Counts(start.Add(2 * time.Second))
	fmt.Printf("%d successes, %d failure\n", counts.Successes, counts.Failures)
	// Output: 0 successes, 1 failure
}

// ExampleByTimeBuckets shows outcomes from the same bucket expiring together.
func ExampleByTimeBuckets() {
	w := window.ByTimeBuckets(time.Second, 2)()
	start := time.Unix(0, 0)
	w.Record(start, window.Failure)
	w.Record(start.Add(500*time.Millisecond), window.Failure)

	boundary := start.Add(2 * time.Second)
	before := w.Counts(boundary.Add(-time.Nanosecond))
	at := w.Counts(boundary)
	fmt.Printf("%d failures before the boundary, %d at the boundary\n",
		before.Failures, at.Failures)
	// Output: 2 failures before the boundary, 0 at the boundary
}
