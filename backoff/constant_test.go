package backoff_test

import (
	"testing"
	"time"

	bc "github.com/stochastic-parrots/gofuse/backoff"
)

func TestConstant_InvalidConfig(t *testing.T) {
	tests := []struct {
		name    string
		timeout time.Duration
	}{
		{
			name:    "ZeroTimeout",
			timeout: 0,
		},
		{
			name:    "NegativeTimeout",
			timeout: -10 * time.Millisecond,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			defer func() {
				if r := recover(); r == nil {
					t.Fatalf("expected panic for %s, got nil", tc.name)
				}
			}()

			_ = bc.Constant(tc.timeout)
		})
	}
}

func TestConstant(t *testing.T) {
	tests := []struct {
		name     string
		delay    time.Duration
		attempts []uint32
	}{
		{
			name:     "PositiveDelay",
			delay:    150 * time.Millisecond,
			attempts: []uint32{0, 1, 3},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			backoff := bc.Constant(tc.delay)

			for _, attempt := range tc.attempts {
				if got := backoff(attempt); got != tc.delay {
					t.Fatalf("attempt %d: got %v, want %v", attempt, got, tc.delay)
				}
			}
		})
	}
}
