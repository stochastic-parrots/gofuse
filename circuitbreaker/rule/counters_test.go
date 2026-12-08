package rule

import (
	"math"
	"testing"
)

// TestCounters_Activity checks admission, completion, consecutive counts and reset.
func TestCounters_Activity(t *testing.T) {
	var c Counters
	c.OnRequest()
	c.OnRequest()
	c.OnExclusion()
	c.OnSuccess()
	if c.Requests() != 2 || c.Exclusions() != 1 || c.InFlight() != 1 || c.Successes() != 1 || c.ConsecutiveSuccesses() != 1 {
		t.Fatalf("unexpected counts after success: %+v", c)
	}
	c.OnFailure()
	if c.InFlight() != 0 || c.Failures() != 1 || c.ConsecutiveFailures() != 1 || c.ConsecutiveSuccesses() != 0 {
		t.Fatalf("unexpected counts after failure: %+v", c)
	}
	c.OnSuccess()
	if c.InFlight() != 0 || c.ConsecutiveFailures() != 0 || c.ConsecutiveSuccesses() != 1 {
		t.Fatalf("unexpected counts after subsequent success: %+v", c)
	}
	c.Clear()
	if c != (Counters{}) {
		t.Fatalf("Clear left counts: %+v", c)
	}
}

// TestCounters_ActivityBeyondUint32 checks cumulative activity counters.
func TestCounters_ActivityBeyondUint32(t *testing.T) {
	c := Counters{requests: math.MaxUint32, exclusions: math.MaxUint32}
	c.OnRequest()
	c.OnExclusion()
	if c.Requests() != 1<<32 || c.Exclusions() != 1<<32 || c.InFlight() != 1 {
		t.Fatalf("unexpected counts beyond uint32: %+v", c)
	}
}
