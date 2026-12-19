# Design - 0000131-restart-mark-survives-a-failed-check

## Feature
- Problem: a failed first reconcile after a boot loses the restart mark of a session that ended with the boot.
- Adoption mode: standard-iterative
- Feature ID: 0000131-restart-mark-survives-a-failed-check
- Discovery: see `plan/current/discovery.md`

## Product Layer
- User stories:
  - US-001: As a developer, I reboot with sessions open, so that each ended session carries the restart mark even if the first check failed
- Acceptance criteria confirmed: 3
- Constraints: a live row that fails a check still reads `unknown`. The step adds no key to `sessions.json`.
- Integrations: none

## Architecture Layer
- Latency target: deferred - recorded in scope
- Availability target: deferred - recorded in scope
- Scalability target: deferred - recorded in scope
- Security: no authentication. No data classification applies.
- Data privacy: no regulated data
- Observability: none added
- Cost boundary: not constrained

## Engineering Layer
- Stack: Go, standard library, `go test`, GitHub Actions, build target local
- Components: `registry` holds `Reconcile` in `src/registry/reconcile.go`
- Data ownership: the registry owns `sessions.json`. The step writes no new field.
- Deployment: none
- API versioning: not applicable

## Component Paths
- src/registry/
- docs/

## Scope
- In: a change to `unknown` keeps the old `updatedAt`. A change from `unknown` to `exited` sets `endedAtRestart` when that time is before the boot. A failed check leaves an `exited` row as it is.
- Out: the `ccl list`, TUI, and `ccl restart` displays, and the mark for a session no check saw live.
- Deferred: nothing deferred

## Assumptions
- A session whose check failed after a boot was live before it. Impact if wrong: a row that never ran gains the mark. `ccl restart` then reopens it.

## Risks
- A row that read `unknown` for a reason other than a boot gains the mark when it exits (low likelihood, low impact).
- Leaving an `exited` row unchanged on a failed check hides no state, because only a new launch revives a row (low likelihood, low impact).

## Dependencies
- Upstream: none
- Downstream: `src/cli/restart.go` and `src/cli/list.go` read `endedAtRestart`
- Approved dependencies: none

## Active Skills
None

## Skill Map
| Requirement | Best-fit Skill | Rationale |
|-------------|----------------|-----------|
| REQ-001 - failed check keeps the restart mark | ravintio-implement | One function change with tests |

## Repo Instructions
- `agent-permissions.md`: never merge into `main`, commit on it, or force-push. The agent may commit, push, and raise PRs elsewhere.
- `grep-tests-before-moving-files.md`: before a step moves a source file, grep the test folders for its old path. This step moves no file.

## Confirmation
Human confirmed this design before proceeding: draft-accepted (initiative) // Date and Time confirmed: 19 Dec 2026 @ 11:58 a.m. GMT
