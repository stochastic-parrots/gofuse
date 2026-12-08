package rule_test

import (
	"fmt"

	"github.com/stochastic-parrots/gofuse/circuitbreaker/rule"
)

// Example shows how to combine opening rules and evaluate completed outcomes.
func Example() {
	open := rule.ConsecutiveFailuresAtLeast(2).Or(rule.FailureRateAtLeast(0.5, 4))
	var counts rule.Counters
	counts.OnSuccess()
	counts.OnFailure()
	fmt.Println(open(counts))
	counts.OnFailure()
	fmt.Println(open(counts))
	// Output:
	// false
	// true
}

// ExampleFailureRateAtLeast shows the minimum sample and inclusive rate.
func ExampleFailureRateAtLeast() {
	open := rule.FailureRateAtLeast(0.5, 4)
	var counts rule.Counters
	counts.OnSuccess()
	counts.OnFailure()
	fmt.Println(open(counts))
	counts.OnSuccess()
	counts.OnFailure()
	fmt.Println(open(counts))
	// Output:
	// false
	// true
}

// ExampleConsecutiveFailuresAtLeast shows how a success resets the sequence.
func ExampleConsecutiveFailuresAtLeast() {
	open := rule.ConsecutiveFailuresAtLeast(2)
	var counts rule.Counters
	counts.OnFailure()
	counts.OnFailure()
	fmt.Println(open(counts))
	counts.OnSuccess()
	fmt.Println(open(counts))
	// Output:
	// true
	// false
}

// ExampleFailuresAtLeast evaluates the total failures in the counters.
func ExampleFailuresAtLeast() {
	open := rule.FailuresAtLeast(2)
	var counts rule.Counters
	counts.OnFailure()
	counts.OnSuccess()
	counts.OnFailure()
	fmt.Println(open(counts))
	// Output: true
}

// ExampleSuccessesAtLeast evaluates the total successes in the counters.
func ExampleSuccessesAtLeast() {
	close := rule.SuccessesAtLeast(2)
	var counts rule.Counters
	counts.OnSuccess()
	counts.OnFailure()
	counts.OnSuccess()
	fmt.Println(close(counts))
	// Output: true
}

// ExampleConsecutiveSuccessesAtLeast shows how a failure resets the sequence.
func ExampleConsecutiveSuccessesAtLeast() {
	close := rule.ConsecutiveSuccessesAtLeast(2)
	var counts rule.Counters
	counts.OnSuccess()
	counts.OnSuccess()
	fmt.Println(close(counts))
	counts.OnFailure()
	fmt.Println(close(counts))
	// Output:
	// true
	// false
}
