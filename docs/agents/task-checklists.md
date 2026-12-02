# Task Checklists

## Code and API

1. Inspect existing code, docs and tests; identify behavior and ownership boundaries.
2. Keep each change cohesive and public contracts explicit, including defaults and compatibility.
3. Add focused tests for new behavior and edge cases; use the existing per-feature file layout.
4. Format changed Go files and run targeted tests, followed by broader checks where warranted.

## Concurrency and Resilience

1. Check state transitions, locking, callback reentry and panics, and stale in-flight completions.
2. Check cancellation before and during waits, cleanup of discarded results, and timeout ownership.
3. Verify window bounds, expiration boundaries, sequence counts, and independent state across instances.
4. Run the race detector for changes affecting concurrent behavior.

## Documentation and Review

1. Keep package and symbol documentation in English and explain observable behavior.
2. Update examples and migration notes when public contracts change.
3. Use the PR template, summarize validation, and identify limitations and risks.
