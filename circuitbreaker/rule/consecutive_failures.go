package rule

// ConsecutiveFailuresAtLeast returns a rule satisfied when the count of consecutive failures reaches limit.
// A zero limit is always satisfied.
func ConsecutiveFailuresAtLeast(limit uint32) OpenWhen {
	return func(c Counters) bool {
		return c.consecutiveFailures >= uint64(limit)
	}
}
