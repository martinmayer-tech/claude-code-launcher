# Design - 0000002-scaffold-and-gates

## Feature
- Problem: The repo holds no product, no Go module, and no quality gates, so unattended steps have nothing to build on or be checked by.
- Adoption mode: greenfield (signal: no `product.yml`, no `docs/about.md`, no Go module, no archive)
- Feature ID: 0000002-scaffold-and-gates
- Discovery: see `plan/current/discovery.md` (raw discovery findings. Do not embed them here. This document records confirmed decisions only)

## Product Layer
- User stories:
  - US-001: As an operator, I run `ccl --version --json`, so that a script reads the version as JSON
  - US-002: As a step author, I add a command in its own file, so that two steps never edit one shared list
  - US-003: As an operator, I run `ccl doctor`, so that I see which environment checks pass
  - US-004: As a maintainer, I rely on one macOS CI job, so that every unattended step passes the same gates
- Acceptance criteria confirmed: 6
- Constraints: Standard library only. Version 0.0.0 baseline. Every command supports `--json`.
- Integrations: none

## Architecture Layer
- Latency target: deferred - recorded in scope
- Availability target: deferred - recorded in scope
- Scalability target: deferred - recorded in scope
- Security: no authentication and no authorisation. The CLI runs as the local user. Data classification: none stored, no credentials read.
- Data privacy: no regulated data
- Observability: standard defaults. Errors go to stderr and the exit code carries the result.
- Cost boundary: not constrained

## Engineering Layer
- Stack: backend Go (standard library only). CI GitHub Actions on macOS. Build target local. No frontend, database, ORM, IaC, cloud, or compute.
- Components: `cli` - the `ccl` entry point, the command registry, the output helpers, and the doctor check registry
- Data ownership: `cli` owns no data
- Deployment: a local binary built with `go build`. No packaging in this step.
- API versioning: not applicable

## Component Paths
- src/cli/
- scripts/
- docs/
- .github/workflows/
- ravintio-overrides/library-standards/go/
- plan/
- ./go.mod
- ./product.yml
- ./.golangci.yml

## Scope
- In: `product.yml`, `docs/about.md`, `go.mod`, and the `cli` component with manifest and docs.
  - The flags `--version`, `--help`, and `--json`.
  - The command registry and the doctor skeleton.
  - The macOS CI job with all gates, and the Go CLI notes.
- Out: every real command, and any release packaging
- Deferred: the `plutil` and `osacompile` gates find no files until steps 2 and 9 add them. Nothing else waits.

## Assumptions
- The `macos-latest` runner has `plutil` and `osacompile` - impact if wrong: the CI job fails and the step adds an install line.
- The Go version in `go.mod` is available to `setup-go` - impact if wrong: CI fails at setup and the step lowers the version.

## Risks
- A linter release changes its defaults and fails CI - likelihood low, impact medium. The CI job pins each tool version.
- Coverage drops below 80% as steps add code - likelihood medium, impact medium. The gate stops the step that causes it.

## Dependencies
- Upstream: none
- Downstream: steps 2 to 12 of initiative 0000001 build on this scaffold
- Approved dependencies: golangci-lint, gofumpt, govulncheck (library, dev tools only, no runtime library). From `initiative.md`.

## Active Skills
None

## Skill Map
| Requirement | Best-fit Skill | Rationale |
|-------------|----------------|-----------|
| All requirements | ravintio-implement | Each requirement is Go code with tests and docs. |

## Repo Instructions
- `agent-permissions.md`: standing grants to commit, push, and raise PRs on any branch except `main`. The agent never merges into `main`.
- `grep-tests-before-moving-files.md`: grep every test folder for a file's old path before a move.

## Confirmation
Human confirmed this design before proceeding: draft-accepted (initiative) // Date and Time confirmed: 22 Nov 2026 @ 10:09 PM local
