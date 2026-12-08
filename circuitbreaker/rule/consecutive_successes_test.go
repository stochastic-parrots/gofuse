package rule

import (
	"math"
	"testing"
)

// TestConsecutiveSuccessesAtLeast checks the threshold against a sequence of outcomes.
func TestConsecutiveSuccessesAtLeast(t *testing.T) {
	var c Counters
	c.OnFailure()
	c.OnSuccess()
	c.OnSuccess()
	for _, tt := range []struct {
		limit uint32
		want  bool
	}{
		{3, false},
		{2, true},
		{0, true},
	} {
		if got := ConsecutiveSuccessesAtLeast(tt.limit)(c); got != tt.want {
			t.Errorf("limit %d: got %t, want %t", tt.limit, got, tt.want)
		}
	}
}

// TestConsecutiveSuccessesAtLeast_Reset checks that a failure resets the consecutive count.
func TestConsecutiveSuccessesAtLeast_Reset(t *testing.T) {
	var c Counters
	c.OnSuccess()
	c.OnFailure()
	if ConsecutiveSuccessesAtLeast(1)(c) {
		t.Error("failure did not reset consecutive successes")
	}
}

// TestConsecutiveSuccessesAtLeast_BeyondUint32 checks the previous count limit.
func TestConsecutiveSuccessesAtLeast_BeyondUint32(t *testing.T) {
	c := Counters{consecutiveSuccesses: math.MaxUint32}
	c.OnSuccess()
	if c.ConsecutiveSuccesses() != 1<<32 || !ConsecutiveSuccessesAtLeast(math.MaxUint32)(c) {
		t.Fatal("success count did not pass the uint32 boundary")
	}
	c.OnFailure()
	if c.ConsecutiveSuccesses() != 0 {
		t.Fatal("failure did not reset consecutive successes")
	}
}
