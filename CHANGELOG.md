# Changelog

Notable changes to this project will be recorded here. Entries under Unreleased describe changes that have not yet been included in a release.

## Unreleased

### Added

- Repository development standards, contribution guidance, issue and pull request templates, and GitHub Actions workflows.
- Constant, capped exponential, and bounded jitter strategies for retry and reset delays in the `backoff` package, with executable examples.
- Size-based, exact time-based, and bucketed time-based outcome windows in `circuitbreaker/window`, with executable examples.
- Composable circuit breaker transition rules and outcome counters in `circuitbreaker/rule`, with executable examples.

### Changed

- Go 1.27 is now the minimum supported version following the update to `gollections` v1.0.0.
