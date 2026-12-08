package rule_test

import (
	"testing"

	"github.com/stochastic-parrots/gofuse/circuitbreaker/rule"
)

// TestOpenWhen_And checks the result and short-circuit behavior of OpenWhen.And.
func TestOpenWhen_And(t *testing.T) {
	tests := []struct {
		name              string
		left, right, want bool
		rightCalls        int
	}{
		{"FalseFalse", false, false, false, 0},
		{"FalseTrue", false, true, false, 0},
		{"TrueFalse", true, false, false, 1},
		{"TrueTrue", true, true, true, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := counters("SFF")
			leftCalls, rightCalls := 0, 0
			left := rule.OpenWhen(func(c rule.Counters) bool {
				leftCalls++
				if c != input {
					t.Error("left rule received different counters")
				}
				return tt.left
			})
			right := rule.OpenWhen(func(c rule.Counters) bool {
				rightCalls++
				if c != input {
					t.Error("right rule received different counters")
				}
				return tt.right
			})
			if got := left.And(right)(input); got != tt.want {
				t.Errorf("result = %t, want %t", got, tt.want)
			}
			if leftCalls != 1 || rightCalls != tt.rightCalls {
				t.Errorf("calls: left = %d, right = %d; want 1 and %d", leftCalls, rightCalls, tt.rightCalls)
			}
		})
	}
}

// TestOpenWhen_Or checks the result and short-circuit behavior of OpenWhen.Or.
func TestOpenWhen_Or(t *testing.T) {
	tests := []struct {
		name              string
		left, right, want bool
		rightCalls        int
	}{
		{"FalseFalse", false, false, false, 1},
		{"FalseTrue", false, true, true, 1},
		{"TrueFalse", true, false, true, 0},
		{"TrueTrue", true, true, true, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := counters("SFF")
			leftCalls, rightCalls := 0, 0
			left := rule.OpenWhen(func(c rule.Counters) bool {
				leftCalls++
				if c != input {
					t.Error("left rule received different counters")
				}
				return tt.left
			})
			right := rule.OpenWhen(func(c rule.Counters) bool {
				rightCalls++
				if c != input {
					t.Error("right rule received different counters")
				}
				return tt.right
			})
			if got := left.Or(right)(input); got != tt.want {
				t.Errorf("result = %t, want %t", got, tt.want)
			}
			if leftCalls != 1 || rightCalls != tt.rightCalls {
				t.Errorf("calls: left = %d, right = %d; want 1 and %d", leftCalls, rightCalls, tt.rightCalls)
			}
		})
	}
}

// TestCloseWhen_And checks the result and short-circuit behavior of CloseWhen.And.
func TestCloseWhen_And(t *testing.T) {
	tests := []struct {
		name              string
		left, right, want bool
		rightCalls        int
	}{
		{"FalseFalse", false, false, false, 0},
		{"FalseTrue", false, true, false, 0},
		{"TrueFalse", true, false, false, 1},
		{"TrueTrue", true, true, true, 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := counters("SFF")
			leftCalls, rightCalls := 0, 0
			left := rule.CloseWhen(func(c rule.Counters) bool {
				leftCalls++
				if c != input {
					t.Error("left rule received different counters")
				}
				return tt.left
			})
			right := rule.CloseWhen(func(c rule.Counters) bool {
				rightCalls++
				if c != input {
					t.Error("right rule received different counters")
				}
				return tt.right
			})
			if got := left.And(right)(input); got != tt.want {
				t.Errorf("result = %t, want %t", got, tt.want)
			}
			if leftCalls != 1 || rightCalls != tt.rightCalls {
				t.Errorf("calls: left = %d, right = %d; want 1 and %d", leftCalls, rightCalls, tt.rightCalls)
			}
		})
	}
}

// TestCloseWhen_Or checks the result and short-circuit behavior of CloseWhen.Or.
func TestCloseWhen_Or(t *testing.T) {
	tests := []struct {
		name              string
		left, right, want bool
		rightCalls        int
	}{
		{"FalseFalse", false, false, false, 1},
		{"FalseTrue", false, true, true, 1},
		{"TrueFalse", true, false, true, 0},
		{"TrueTrue", true, true, true, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			input := counters("SFF")
			leftCalls, rightCalls := 0, 0
			left := rule.CloseWhen(func(c rule.Counters) bool {
				leftCalls++
				if c != input {
					t.Error("left rule received different counters")
				}
				return tt.left
			})
			right := rule.CloseWhen(func(c rule.Counters) bool {
				rightCalls++
				if c != input {
					t.Error("right rule received different counters")
				}
				return tt.right
			})
			if got := left.Or(right)(input); got != tt.want {
				t.Errorf("result = %t, want %t", got, tt.want)
			}
			if leftCalls != 1 || rightCalls != tt.rightCalls {
				t.Errorf("calls: left = %d, right = %d; want 1 and %d", leftCalls, rightCalls, tt.rightCalls)
			}
		})
	}
}
