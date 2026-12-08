package rule

// SuccessesAtLeast returns a rule satisfied when the count of successes reaches limit.
// A zero limit is always satisfied.
func SuccessesAtLeast(limit uint32) CloseWhen {
	return func(c Counters) bool {
		return c.Window.Successes >= uint64(limit)
	}
}
