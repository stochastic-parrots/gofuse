# Agent Instructions

Before changing this repository, read [project standards](docs/agents/project-standards.md) and use the [agent guide](docs/agents/agent-guide.md) to select the relevant checks. Follow the user's instructions when they conflict with these guidelines.

1. Inspect the relevant package, documentation, and nearest existing test before editing.
2. Preserve unrelated changes. Keep each change focused and public API, documentation, examples, and tests consistent.
3. Use `gollections` when its public structures fit the use case; identify missing operations or unsuitable contracts instead of relying on its `internal` packages.
4. Run appropriate targeted verification, then broader checks when shared behavior changes.
5. Report changes, verification, and material limitations.
