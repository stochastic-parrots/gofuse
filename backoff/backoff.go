package backoff

import "time"

// Backoff computes a delay for a zero-based attempt index. The first delay
// uses index zero. Callers define how to handle a nil Backoff or a nonpositive
// delay from a custom strategy.
type Backoff func(attempt uint32) time.Duration
