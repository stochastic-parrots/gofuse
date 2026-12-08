package rule

// ConsecutiveSuccessesAtLeast returns a rule satisfied when the count of consecutive successes reaches limit.
// A zero limit is always satisfied.
func ConsecutiveSuccessesAtLeast(limit uint32) CloseWhen {
	return func(c Counters) bool {
		return c.consecutiveSuccesses >= uint64(limit)
	}
}
