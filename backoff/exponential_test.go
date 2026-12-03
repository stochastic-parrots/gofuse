package backoff_test

import (
	"testing"
	"time"

	bc "github.com/stochastic-parrots/gofuse/backoff"
)

func TestExponential_InvalidConfig(t *testing.T) {
	tests := []struct {
		name    string
		initial time.Duration
		maximum time.Duration
	}{
		{
			name:    "ZeroInitial",
			initial: 0,
			maximum: time.Second,
		},
		{
			name:    "NegativeInitial",
			initial: -10 * time.Millisecond,
			maximum: time.Second,
		},
		{
			name:    "MaximumLessThanInitial",
			initial: 500 * time.Millisecond,
			maximum: 200 * time.Millisecond,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			defer func() {
				if r := recover(); r == nil {
					t.Fatalf("expected panic for %s, got nil", tc.name)
				}
			}()

			_ = bc.Exponential(tc.initial, tc.maximum)
		})
	}
}

func TestExponential(t *testing.T) {
	t.Run("ExponentialGrowthAndCap", func(t *testing.T) {
		base := 100 * time.Millisecond
		maxDelay := 1 * time.Second
		backoff := bc.Exponential(base, maxDelay)

		if got := backoff(0); got != 100*time.Millisecond {
			t.Fatalf("attempt 0: got %v, want 100ms", got)
		}
		if got := backoff(1); got != 200*time.Millisecond {
			t.Fatalf("attempt 1: got %v, want 200ms", got)
		}
		if got := backoff(2); got != 400*time.Millisecond {
			t.Fatalf("attempt 2: got %v, want 400ms", got)
		}
		if got := backoff(3); got != 800*time.Millisecond {
			t.Fatalf("attempt 3: got %v, want 800ms", got)
		}
		if got := backoff(4); got != maxDelay {
			t.Fatalf("attempt 4: got %v, want cap %v", got, maxDelay)
		}
	})

	t.Run("LargeAttempts", func(t *testing.T) {
		base := 10 * time.Millisecond
		maxDelay := 5 * time.Second
		backoff := bc.Exponential(base, maxDelay)

		for _, attempt := range []uint32{30, 62, 63, 1000, ^uint32(0)} {
			got := backoff(attempt)
			if got < 0 || got > maxDelay {
				t.Fatalf("attempt %d: got %v outside [0, %v]", attempt, got, maxDelay)
			}
		}
	})
}
