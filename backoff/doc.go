// Package backoff provides strategies for calculating retry and reset delays.
// Callers manage waiting and cancellation.
//
// Strategies returned by [Constant] and [Exponential] are safe for concurrent
// use. A strategy returned by [Jitter] requires a concurrency-safe randomizer
// when shared across goroutines.
package backoff
