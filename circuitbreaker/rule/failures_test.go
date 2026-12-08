package rule_test

import (
	"testing"

	"github.com/stochastic-parrots/gofuse/circuitbreaker/rule"
)

// TestFailuresAtLeast checks the threshold against a sequence of outcomes.
func TestFailuresAtLeast(t *testing.T) {
	c := counters("FFSSF")
	for _, tt := range []struct {
		limit uint32
		want  bool
	}{
		{4, false},
		{3, true},
		{0, true},
	} {
		if got := rule.FailuresAtLeast(tt.limit)(c); got != tt.want {
			t.Errorf("limit %d: got %t, want %t", tt.limit, got, tt.want)
		}
	}
}
