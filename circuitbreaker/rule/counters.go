package rule

import "github.com/stochastic-parrots/gofuse/circuitbreaker/window"

// Counters tracks activity for one circuit generation. Window contains recent
// completed outcomes; consecutive counts span the generation independently.
// Mutation requires external synchronization.
type Counters struct {
	requests, exclusions uint64
	// Window contains completed outcomes in the active window or probe phase.
	Window               window.Counts
	inFlight             uint32
	consecutiveSuccesses uint64
	consecutiveFailures  uint64
}

// Requests returns the number of admitted requests.
func (c *Counters) Requests() uint64 {
	return c.requests
}

// Exclusions returns the number of rejected requests.
func (c *Counters) Exclusions() uint64 {
	return c.exclusions
}

// Successes returns the number of completed successful requests.
func (c *Counters) Successes() uint64 {
	return c.Window.Successes
}

// Failures returns the number of completed failed requests.
func (c *Counters) Failures() uint64 {
	return c.Window.Failures
}

// InFlight returns the number of admitted requests still in progress.
func (c *Counters) InFlight() uint32 {
	return c.inFlight
}

// ConsecutiveSuccesses returns the number of successes since the last failure.
func (c *Counters) ConsecutiveSuccesses() uint64 {
	return c.consecutiveSuccesses
}

// ConsecutiveFailures returns the number of failures since the last success.
func (c *Counters) ConsecutiveFailures() uint64 {
	return c.consecutiveFailures
}

// OnRequest records an admitted request.
func (c *Counters) OnRequest() {
	c.requests++
	c.inFlight++
}

// OnSuccess records a successful completion and releases its in-flight slot.
func (c *Counters) OnSuccess() {
	c.consecutiveFailures = 0
	c.consecutiveSuccesses++
	c.Window.Successes++
	if c.inFlight > 0 {
		c.inFlight--
	}
}

// OnFailure records a failed completion and releases its in-flight slot.
func (c *Counters) OnFailure() {
	c.consecutiveSuccesses = 0
	c.consecutiveFailures++
	c.Window.Failures++
	if c.inFlight > 0 {
		c.inFlight--
	}
}

// OnExclusion records a rejected request.
func (c *Counters) OnExclusion() {
	c.exclusions++
}

// Clear resets all counts for a new circuit generation.
func (c *Counters) Clear() {
	c.requests = 0
	c.Window.Successes = 0
	c.Window.Failures = 0
	c.exclusions = 0
	c.inFlight = 0
	c.consecutiveSuccesses = 0
	c.consecutiveFailures = 0
}
