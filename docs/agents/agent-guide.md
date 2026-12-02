# Agent Guide

`gofuse` is a Go resilience library. `backoff` provides delay strategies; `circuitbreaker` owns state transitions and classification; `circuitbreaker/rule` defines rules and counters; `circuitbreaker/window` records recent outcomes; `retry` controls repeated attempts. `gollections` is a production dependency for suitable collection structures.

Before editing, inspect the relevant public contract, implementation, package docs, and tests. Check Git status when available and preserve unrelated work. Read [project standards](project-standards.md) and the relevant [checklist](task-checklists.md).

For stateful or concurrent changes, identify ownership, locking, callback execution, panic behavior, stale completions, and cancellation semantics. For retry changes, consider idempotency, result ownership, cleanup, and composition with the breaker. Use `testing/synctest` for deterministic time and synchronization when appropriate.
