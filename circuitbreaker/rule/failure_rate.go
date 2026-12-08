package rule

import "math/bits"

// FailureRateAtLeast returns an opening rule based on completed requests.
// rate is a fraction (0.01 means 1% and 0.5 means 50%); minRequests is the
// minimum sample size. The rate threshold is inclusive. An empty sample never
// satisfies the rule, even if rate and minRequests are zero. With a nonempty
// sample, a zero rate is satisfied when the minimum sample size is reached.
// Counts reflect the configured window, if any, in the closed state.
// It panics if rate is NaN or outside [0, 1].
func FailureRateAtLeast(rate float64, minRequests uint32) OpenWhen {
	if !(rate >= 0 && rate <= 1) {
		panic("rule: failure rate must be between 0 and 1")
	}
	return func(c Counters) bool {
		successes := c.Window.Successes
		failures := c.Window.Failures
		total, carry := bits.Add64(successes, failures, 0)
		if rate == 1 {
			return successes == 0 && failures > 0 && failures >= uint64(minRequests)
		}
		if carry != 0 {
			return float64(failures)/(float64(successes)+float64(failures)) >= rate
		}

		return total > 0 &&
			total >= uint64(minRequests) &&
			float64(failures)/float64(total) >= rate
	}
}
