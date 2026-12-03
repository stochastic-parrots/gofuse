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

## Development

Go 1.25 or newer is required. See [CONTRIBUTING.md](CONTRIBUTING.md) for the development workflow and [CHANGELOG.md](CHANGELOG.md) for notable changes.
