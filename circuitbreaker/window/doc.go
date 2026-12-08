// Package window counts recent outcomes for circuit breakers.
//
// [BySize] retains a fixed number of outcomes. [ByTime] expires each outcome
// by age. [ByTimeBuckets] groups outcomes in fixed-width buckets to bound
// storage by the number of buckets.
//
// Each [Factory] creates an independent [Window]. Callers synchronize access
// to a shared window.
package window
