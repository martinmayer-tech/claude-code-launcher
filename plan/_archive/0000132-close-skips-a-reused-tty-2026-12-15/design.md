# Design - 0000132-close-skips-a-reused-tty

## Feature
- Problem: `ccl close` on an exited row can close an unrelated shell window that holds the old tty of that row.
- Adoption mode: standard-iterative
- Feature ID: 0000132-close-skips-a-reused-tty
- Discovery: see `plan/current/discovery.md`

## Product Layer
- User stories:
  - US-001: As a developer, I run `ccl close` on an exited row, so that no unrelated shell window closes.
- Acceptance criteria confirmed: 3
- Constraints: a row that reads `running` keeps its tty match. The `verify` tty check stays as it is.
- Integrations: none

## Architecture Layer
- Latency target: deferred - recorded in scope
- Availability target: deferred - recorded in scope
- Scalability target: deferred - recorded in scope
- Security: no authentication. A close never touches a window the entry does not own. No data classification applies.
- Data privacy: no regulated data
- Observability: none added
- Cost boundary: not constrained

## Engineering Layer
- Stack: Go, standard library, `go test`, GitHub Actions, build target local
- Components: `sessions` holds `Closer.Close` and `findWindow` in `src/sessions/close.go`
- Data ownership: the registry owns `sessions.json`. The step writes no data.
- Deployment: none
- API versioning: not applicable

## Component Paths
- src/sessions/
- docs/

## Scope
- In: `findWindow` skips the tty match when the entry status is `exited`. It keeps the window id match.
- Match rule: the title must still name the session.
- Out: the `verify` tty check, the `ccl list` display, and the registry reconcile rules.
- Deferred: nothing deferred

## Assumptions
- The title of a ccl window still starts with `ccl:{name}:` after the session exits. Impact if wrong: an exited row finds no window and the close only marks the row.

## Risks
- A window of an exited row moved to a new window id leaves its window open (low likelihood, low impact).

## Dependencies
- Upstream: none
- Downstream: `src/cli/close.go` calls `Closer.Close` and `CloseAll`
- Approved dependencies: none

## Active Skills
None

## Skill Map
| Requirement | Best-fit Skill | Rationale |
|-------------|----------------|-----------|
| REQ-001 - exited row skips the tty lookup | ravintio-implement | One function change with one test |

## Repo Instructions
- `agent-permissions.md`: never merge into `main`, commit on it, or force-push. The agent may commit, push, and raise PRs elsewhere.
- `grep-tests-before-moving-files.md`: before a step moves a source file, grep the test folders for its old path. This step moves no file.

## Confirmation
Human confirmed this design before proceeding: draft-accepted (initiative) // Date and Time confirmed: 15 Dec 2026 @ 03:21 AM GMT
