# Contributing

Keep changes focused and preserve clear public contracts for resilience policies. Before substantial API changes, search existing issues and pull requests and open an issue describing the use case, proposal, alternatives and compatibility impact. Read [agent project standards](docs/agents/project-standards.md) and the relevant package documentation.

## Development

1. Create a focused branch, for example `feature/retry-policy` or `fix/circuitbreaker-lock`.
2. Keep code, tests, package documentation and examples consistent. Use public `gollections` structures where appropriate.
3. Format changed Go files and run targeted tests. Use `go test ./...` for shared behavior and `go test -race ./...` for concurrency-sensitive work.
4. Run `make lint` for public API, documentation or broad behavior changes. It requires `golangci-lint` v2 and `gopls` in PATH.
5. Open a pull request using the template, explain compatibility and report the checks actually run.

## Branches and Releases

Feature and fix pull requests target `develop` and use squash merge. Pull requests targeting `main` must originate from this repository's `develop` or `release/*` branches and use merge commits. The promotion workflow opens or updates a `develop` to `main` pull request; it requires both branches and the repository setting allowing GitHub Actions to create and approve pull requests. Workflow runs created by the GitHub token may require maintainer approval.

Use Conventional Commit titles such as `feat(retry): add retry classification` or `fix(circuitbreaker): release lock after panic`. Production code may depend on the Go standard library, this module and `gollections`; update `.golangci.yml` when approving another dependency.
