package backoff_test

import (
	"fmt"
	"math/rand/v2"
	"time"

	"github.com/stochastic-parrots/gofuse/backoff"
)

// Example shows how to wait between attempts with an exponential backoff.
func Example() {
	delay := backoff.Exponential(time.Millisecond, 4*time.Millisecond)

	// Simulate a transient failure on the first two calls.
	calls := 0
	try := func() bool {
		calls++
		return calls == 3
	}

	const maxAttempts uint32 = 4
	for attempt := range maxAttempts {
		if try() {
			fmt.Println("success")
			break
		}
		if attempt+1 < maxAttempts {
			wait := delay(attempt)
			fmt.Println("retry in", wait)
			time.Sleep(wait)
		}
	}

	// Output:
	// retry in 1ms
	// retry in 2ms
	// success
}

// ExampleConstant uses a fixed delay for two different attempt indices.
func ExampleConstant() {
	delay := backoff.Constant(150 * time.Millisecond)
	fmt.Println(delay(0), delay(3))
	// Output: 150ms 150ms
}

// ExampleExponential shows how the maximum caps the growing delay.
func ExampleExponential() {
	delay := backoff.Exponential(100*time.Millisecond, 750*time.Millisecond)
	fmt.Println(delay(0), delay(1), delay(2), delay(3), delay(4))
	// Output: 100ms 200ms 400ms 750ms 750ms
}

// ExampleJitter uses a standard library randomizer to sample the first delay.
func ExampleJitter() {
	delay := backoff.Jitter(100*time.Millisecond, 800*time.Millisecond, rand.Int64N)
	first := delay(0)
	fmt.Println(first >= 50*time.Millisecond && first <= 100*time.Millisecond)
	// Output: true
}
