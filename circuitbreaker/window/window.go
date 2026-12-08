package window

import "time"

// Outcome represents the result of a completed operation. Its zero value is
// [Failure].
type Outcome bool

const (
	// Failure represents a failed operation.
	Failure Outcome = false

	// Success represents a successful operation.
	Success Outcome = true
)

// Counts reports the number of successful and failed outcomes retained by a
// window. Its zero value represents an empty window. Each count wraps modulo
// 2^64 if more than the maximum uint64 outcomes of that kind are retained.
type Counts struct {
	Successes uint64
	Failures  uint64
}

// Window records completed outcomes and reports the ones it retains.
// Callers must synchronize access to a shared window. Time-based windows
// require nondecreasing timestamps across Record and Counts calls between
// resets.
type Window interface {
	// Record adds an outcome at its completion time. BySize ignores at.
	Record(at time.Time, outcome Outcome)

	// Counts returns the totals at now. Time-based windows expire old
	// outcomes before returning. BySize ignores now.
	Counts(now time.Time) Counts

	// Clear discards all outcomes and resets the window's time state.
	Clear()
}

// Factory creates a new empty window. Each call must return independent state.
type Factory func() Window
