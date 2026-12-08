package rule

// FailuresAtLeast returns a rule satisfied when the count of failures reaches limit.
// A zero limit is always satisfied.
func FailuresAtLeast(limit uint32) OpenWhen {
	return func(c Counters) bool {
		return c.Window.Failures >= uint64(limit)
	}
}
