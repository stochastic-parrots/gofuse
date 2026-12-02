# Gofuse Project Standards

## Project and API

- Keep packages focused and policies usable outside HTTP; keep protocol-specific decisions in callers.
- Document defaults, zero values, error and panic behavior, ownership, concurrency, cancellation, callback contracts, and time semantics for public APIs.
- Preserve public behavior unless a change is explicitly requested or justified. Describe breaking changes and migration.
- Use public `gollections` structures when appropriate. Report missing functionality; do not import another module's `internal` packages.
- Treat windows, backoff, retry and circuit-breaker state as separate concerns. Document window boundaries, sampling, and boundedness.
- Account for results carrying resources when a retry discards an intermediate result. Never silently retry non-idempotent work without documenting caller responsibility.
- Execute user operations outside state locks. Specify whether callbacks may run concurrently or reenter the same object; preserve synchronization and state invariants on panic.

## Code, Documentation, and Tests

- Use gofmt, standard Go naming, short singular package names, explicit errors and small focused files. One source and corresponding test file should represent a cohesive feature.
- Document packages in `doc.go`. Document public and private functions, methods and types in English, explaining contracts and invariants.
- Use `Test<Type>_<Method>` for methods and `Test<Function>` for package functions; name subtests in compact PascalCase. Favor straightforward tests over unnecessary abstractions.
- Test boundary cases, cancellation, resource ownership, transitions and concurrency when relevant. Prefer the standard library; use `testing/synctest` where it simplifies timing and coordination.
- Keep package docs, examples, tests and any README guidance aligned with public behavior. Add benchmarks when performance-sensitive behavior needs evidence.

## Workflow and Verification

- Check existing issues and pull requests before proposing significant API changes. Follow the issue and pull request templates.
- Follow the `develop` to `main` flow in CI: feature pull requests target `develop`; promotion pull requests to `main` originate from `develop` or `release/*` in this repository.
- Run targeted tests first, then `go test ./...` for shared behavior. Run `go test -race ./...` for concurrency-sensitive changes. Run `make lint` for API, documentation or broad implementation changes when tools are available.
- Use Conventional Commit titles, for example `feat(retry): add result classifier` or `fix(circuitbreaker): release lock after panic`.
- Never report a check as passed if it was not run; state relevant environment limitations.
