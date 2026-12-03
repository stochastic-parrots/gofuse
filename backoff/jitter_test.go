package backoff_test

import (
	"math"
	"testing"
	"time"

	bc "github.com/stochastic-parrots/gofuse/backoff"
)

func TestJitter_InvalidConfig(t *testing.T) {
	randomizer := func(n int64) int64 { return n / 2 }

	tests := []struct {
		name       string
		initial    time.Duration
		maximum    time.Duration
		randomizer func(int64) int64
	}{
		{
			name:       "ZeroInitial",
			initial:    0,
			maximum:    time.Second,
			randomizer: randomizer,
		},
		{
			name:       "NegativeInitial",
			initial:    -10 * time.Millisecond,
			maximum:    time.Second,
			randomizer: randomizer,
		},
		{
			name:       "MaximumLessThanInitial",
			initial:    500 * time.Millisecond,
			maximum:    200 * time.Millisecond,
			randomizer: randomizer,
		},
		{
			name:       "NilRandomizer",
			initial:    100 * time.Millisecond,
			maximum:    time.Second,
			randomizer: nil,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			defer func() {
				if r := recover(); r == nil {
					t.Fatalf("expected panic for %s, got nil", tc.name)
				}
			}()

			_ = bc.Jitter(tc.initial, tc.maximum, tc.randomizer)
		})
	}
}

func TestJitter(t *testing.T) {
	tests := []struct {
		name         string
		initial      time.Duration
		maximum      time.Duration
		attempt      uint32
		minimumDelay time.Duration
		maximumDelay time.Duration
	}{
		{
			name:         "FirstAttempt",
			initial:      100 * time.Millisecond,
			maximum:      800 * time.Millisecond,
			minimumDelay: 50 * time.Millisecond,
			maximumDelay: 100 * time.Millisecond,
		},
		{
			name:         "ExponentialGrowth",
			initial:      100 * time.Millisecond,
			maximum:      800 * time.Millisecond,
			attempt:      2,
			minimumDelay: 200 * time.Millisecond,
			maximumDelay: 400 * time.Millisecond,
		},
		{
			name:         "ExactMaximum",
			initial:      100 * time.Millisecond,
			maximum:      800 * time.Millisecond,
			attempt:      3,
			minimumDelay: 400 * time.Millisecond,
			maximumDelay: 800 * time.Millisecond,
		},
		{
			name:         "MaximumDuringGrowth",
			initial:      100 * time.Millisecond,
			maximum:      750 * time.Millisecond,
			attempt:      3,
			minimumDelay: 375 * time.Millisecond,
			maximumDelay: 750 * time.Millisecond,
		},
		{
			name:         "OddNanoseconds",
			initial:      5 * time.Nanosecond,
			maximum:      5 * time.Nanosecond,
			minimumDelay: 3 * time.Nanosecond,
			maximumDelay: 5 * time.Nanosecond,
		},
		{
			name:         "OneNanosecond",
			initial:      time.Nanosecond,
			maximum:      time.Nanosecond,
			minimumDelay: time.Nanosecond,
			maximumDelay: time.Nanosecond,
		},
		{
			name:         "LargestDurationAndAttempt",
			initial:      time.Nanosecond,
			maximum:      math.MaxInt64,
			attempt:      math.MaxUint32,
			minimumDelay: math.MaxInt64/2 + 1,
			maximumDelay: math.MaxInt64,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			wantBound := int64(tc.maximumDelay-tc.minimumDelay) + 1
			var offset int64
			var calls int
			backoff := bc.Jitter(tc.initial, tc.maximum, func(n int64) int64 {
				calls++
				if n != wantBound {
					t.Fatalf("randomizer argument: got %d, want %d", n, wantBound)
				}
				return offset
			})

			if got := backoff(tc.attempt); got != tc.minimumDelay {
				t.Fatalf("minimum delay: got %v, want %v", got, tc.minimumDelay)
			}

			offset = wantBound - 1
			if got := backoff(tc.attempt); got != tc.maximumDelay {
				t.Fatalf("maximum delay: got %v, want %v", got, tc.maximumDelay)
			}

			if calls != 2 {
				t.Fatalf("randomizer calls: got %d, want 2", calls)
			}
		})
	}
}

func TestJitter_InvalidRandomizerResult(t *testing.T) {
	tests := []struct {
		name       string
		randomizer func(int64) int64
	}{
		{"Negative", func(int64) int64 { return -1 }},
		{"UpperBound", func(n int64) int64 { return n }},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			backoff := bc.Jitter(time.Millisecond, time.Second, tc.randomizer)
			defer func() {
				if r := recover(); r == nil {
					t.Fatal("expected panic for an invalid randomizer result")
				}
			}()

			_ = backoff(0)
		})
	}
}
