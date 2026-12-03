package backoff

import "time"

// Constant returns a [Backoff] that yields delay for every attempt.
// For example, with a delay of 150ms, attempts 0 and 3 both yield 150ms.
//
// Constant panics if delay is not positive.
func Constant(delay time.Duration) Backoff {
	if delay <= 0 {
		panic("backoff: delay must be positive")
	}

	return func(_ uint32) time.Duration {
		return delay
	}
}
