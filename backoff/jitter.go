package backoff

import "time"

// Jitter uses [Exponential] to calculate a base delay for each attempt. It
// returns a delay between half the base rounded up to a whole nanosecond
// and the full base, inclusive. The result is always positive and at most
// maximum. The same rule applies once the base reaches maximum.
//
// Each call to the returned Backoff calls randomizer(n) once, where n is
// the number of whole nanoseconds in half the base, plus one. The randomizer
// must return an integer in [0, n) and must support concurrent calls if the
// Backoff is used concurrently.
//
// Jitter panics if initial is not positive, maximum is less than initial,
// or randomizer is nil. The returned Backoff panics if randomizer returns
// a value outside [0, n). Panics from randomizer propagate to the caller.
func Jitter(initial, maximum time.Duration, randomizer func(int64) int64) Backoff {
	baseDelay := Exponential(initial, maximum)
	if randomizer == nil {
		panic("backoff: jitter randomizer cannot be nil")
	}

	return func(attempt uint32) time.Duration {
		base := baseDelay(attempt)
		half := base / 2
		n := int64(half) + 1
		offset := randomizer(n)
		if offset < 0 || offset >= n {
			panic("backoff: jitter randomizer must return a value in [0, n)")
		}

		return base - half + time.Duration(offset)
	}
}
