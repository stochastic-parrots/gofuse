package rule_test

import (
	"math"
	"testing"

	"github.com/stochastic-parrots/gofuse/circuitbreaker/rule"
	"github.com/stochastic-parrots/gofuse/circuitbreaker/window"
)

// counters builds a sequence of completed outcomes for rule evaluation.
func counters(outcomes string) rule.Counters {
	var c rule.Counters
	for _, outcome := range outcomes {
		c.OnRequest()
		if outcome == 'S' {
			c.OnSuccess()
		} else {
			c.OnFailure()
		}
	}
	return c
}

// TestFailureRateAtLeast checks the minimum sample and inclusive fraction boundaries.
func TestFailureRateAtLeast(t *testing.T) {
	tests := []struct {
		name, outcomes string
		rate           float64
		minimum        uint32
		want           bool
	}{
		{"EmptySample", "", 0, 0, false},
		{"BelowMinimum", "SF", .5, 3, false},
		{"AtMinimumAndRate", "SF", .5, 2, true},
		{"BelowRate", "SSF", .5, 3, false},
		{"AboveRate", "SFF", .5, 3, true},
		{"AllSuccesses", "SS", 0, 2, true},
		{"AllFailures", "FF", 1, 2, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := rule.FailureRateAtLeast(tt.rate, tt.minimum)(counters(tt.outcomes)); got != tt.want {
				t.Errorf("got %t, want %t", got, tt.want)
			}
		})
	}
}

// TestFailureRateAtLeast_LargeCounts checks aggregation beyond uint64.
func TestFailureRateAtLeast_LargeCounts(t *testing.T) {
	counts := rule.Counters{Window: window.Counts{
		Successes: math.MaxUint64,
		Failures:  math.MaxUint64,
	}}
	if !rule.FailureRateAtLeast(0.5, math.MaxUint32)(counts) {
		t.Fatal("expected half the outcomes to be failures")
	}
	if rule.FailureRateAtLeast(0.6, math.MaxUint32)(counts) {
		t.Fatal("failure rate exceeded the expected threshold")
	}
	if rule.FailureRateAtLeast(1, 0)(counts) {
		t.Fatal("successes must prevent a 100% failure rate")
	}
}

// TestFailureRateAtLeast_InvalidRate rejects invalid fractions at construction.
func TestFailureRateAtLeast_InvalidRate(t *testing.T) {
	tests := []struct {
		name string
		rate float64
	}{
		{"Negative", -0.1},
		{"AboveOne", 1.1},
		{"NaN", math.NaN()},
		{"PositiveInfinity", math.Inf(1)},
		{"NegativeInfinity", math.Inf(-1)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Fatal("expected panic")
				}
			}()
			rule.FailureRateAtLeast(tt.rate, 0)
		})
	}
}
