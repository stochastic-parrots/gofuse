package rule_test

import (
	"testing"

	"github.com/stochastic-parrots/gofuse/circuitbreaker/rule"
)

// TestSuccessesAtLeast checks the threshold against a sequence of outcomes.
func TestSuccessesAtLeast(t *testing.T) {
	c := counters("FFSSF")
	for _, tt := range []struct {
		limit uint32
		want  bool
	}{
		{3, false},
		{2, true},
		{0, true},
	} {
		if got := rule.SuccessesAtLeast(tt.limit)(c); got != tt.want {
			t.Errorf("limit %d: got %t, want %t", tt.limit, got, tt.want)
		}
	}
}
