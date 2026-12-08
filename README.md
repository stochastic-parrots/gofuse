# gofuse

[![CI](https://github.com/stochastic-parrots/gofuse/actions/workflows/ci.yml/badge.svg?branch=develop)](https://github.com/stochastic-parrots/gofuse/actions/workflows/ci.yml)
[![Coverage reports](https://img.shields.io/badge/coverage-reports-blue)](https://github.com/stochastic-parrots/gofuse/actions/workflows/ci.yml?query=branch%3Adevelop)

Go resilience primitives for controlling calls to dependencies. The project is under development; its API and behavior may change before the first release.

## Backoff

The `backoff` package calculates delays for retries and resets. `Constant` uses a fixed delay, `Exponential` doubles the delay up to a maximum, and `Jitter` samples from the upper half of the capped exponential delay.

The first delay uses attempt index zero. The caller handles waiting and cancellation.

```go
package main

import (
	"fmt"
	"time"

	"github.com/stochastic-parrots/gofuse/backoff"
)

func main() {
	delay := backoff.Exponential(100*time.Millisecond, 750*time.Millisecond)
	fmt.Println(delay(0), delay(1), delay(3)) // 100ms 200ms 750ms
}
```

See a retry loop and examples of all three strategies in the [executable examples](backoff/example_test.go).

## Window

The `circuitbreaker/window` package counts recent successes and failures.
`BySize` retains the latest outcomes, `ByTime` expires outcomes individually,
and `ByTimeBuckets` groups outcomes into fixed-width buckets to bound storage.
Each factory call creates an independent window. Time-based windows require
nondecreasing timestamps, and shared windows require external synchronization.

```go
package main

import (
	"fmt"
	"time"

	"github.com/stochastic-parrots/gofuse/circuitbreaker/window"
)

func main() {
	start := time.Now()
	w := window.BySize(2)()
	w.Record(start, window.Failure)
	w.Record(start, window.Success)
	w.Record(start, window.Success)
	counts := w.Counts(start)
	fmt.Println(counts.Successes, counts.Failures) // 2 0
}
```

See [executable examples](circuitbreaker/window/example_test.go) for each
strategy and a comparison of expiration boundaries.

## Rules

The `circuitbreaker/rule` package defines composable conditions for opening
and closing a circuit breaker. Rules can evaluate total or consecutive outcomes
and the failure rate. Failure rates are fractions, so `0.01` means 1%.

```go
package main

import (
	"fmt"

	"github.com/stochastic-parrots/gofuse/circuitbreaker/rule"
)

func main() {
	open := rule.ConsecutiveFailuresAtLeast(2).Or(rule.FailureRateAtLeast(0.5, 4))
	var counts rule.Counters
	counts.OnFailure()
	counts.OnFailure()
	fmt.Println(open(counts)) // true
}
```

See [executable examples](circuitbreaker/rule/example_test.go) for each rule.

## Development

Go 1.27 or newer is required. See [CONTRIBUTING.md](CONTRIBUTING.md) for the development workflow and [CHANGELOG.md](CHANGELOG.md) for notable changes.
