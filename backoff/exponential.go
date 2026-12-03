package backoff

import "time"

// Exponential returns a [Backoff] that starts at initial on attempt zero and
// doubles the delay for each subsequent attempt, capped at maximum.
// With initial set to 100ms and maximum set to 750ms, the first five delays
// are 100ms, 200ms, 400ms, 750ms, and 750ms.
//
// Exponential panics if initial is not positive or maximum is less than initial.
func Exponential(initial, maximum time.Duration) Backoff {
	if initial <= 0 {
		panic("backoff: initial delay must be positive")
	}

	if maximum < initial {
		panic("backoff: maximum delay must be at least initial delay")
	}

	return func(attempt uint32) time.Duration {
		delay := initial

		for attempt > 0 && delay < maximum {
			if delay > maximum/2 {
				return maximum
			}

			delay *= 2
			attempt--
		}

		return delay
	}
}
