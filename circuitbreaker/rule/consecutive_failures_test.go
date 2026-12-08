package rule

import (
	"math"
	"testing"
)

// TestConsecutiveFailuresAtLeast checks the threshold against a sequence of outcomes.
func TestConsecutiveFailuresAtLeast(t *testing.T) {
	var c Counters
	c.OnFailure()
	c.OnFailure()
	c.OnSuccess()
	c.OnSuccess()
	c.OnFailure()
	for _, tt := range []struct {
		limit uint32
		want  bool
	}{
		{2, false},
		{1, true},
		{0, true},
	} {
		if got := ConsecutiveFailuresAtLeast(tt.limit)(c); got != tt.want {
			t.Errorf("limit %d: got %t, want %t", tt.limit, got, tt.want)
		}
	}
}

// TestConsecutiveFailuresAtLeast_BeyondUint32 checks the previous count limit.
func TestConsecutiveFailuresAtLeast_BeyondUint32(t *testing.T) {
	c := Counters{consecutiveFailures: math.MaxUint32}
	c.OnFailure()
	if c.ConsecutiveFailures() != 1<<32 || !ConsecutiveFailuresAtLeast(math.MaxUint32)(c) {
		t.Fatal("failure count did not pass the uint32 boundary")
	}
	c.OnSuccess()
	if c.ConsecutiveFailures() != 0 {
		t.Fatal("success did not reset consecutive failures")
	}
}
