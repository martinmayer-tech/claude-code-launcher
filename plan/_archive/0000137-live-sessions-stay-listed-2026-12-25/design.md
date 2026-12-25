# Design - 0000137-live-sessions-stay-listed

## Feature
- Problem: a live session can vanish from `ccl list` and the TUI. The cli tests can cause it by writing to the real `sessions.json`.
- Adoption mode: standard-iterative
- Feature ID: 0000137-live-sessions-stay-listed
- Discovery: see `plan/current/discovery.md`
- Track: light
- Version: 0.36.6 (patch)

## Product Layer
- User stories:
  - US-001: As a developer, I run `go test ./...`, so that my own ccl session list stays unchanged.
  - US-002: As a ccl user, I see every live session, so that a wrong `exited` row never hides one.
- Acceptance criteria confirmed: 5
  - AC-1: a checksum of the real `sessions.json` stays the same across a `go test ./...` run.
  - AC-2: a test shows that `TestMain` stops the `cli` package when the default data folder resolves outside its temporary folder.
  - AC-3: an `exited` row returns to `running` or `waiting` when a live process on its tty has a session file with the row's own id. A reused tty with a different id leaves the row `exited`. If two rows hold the id, only the most recently updated row returns.
  - AC-4: a session whose id only an `exited` row holds shows in the external list.
  - AC-5: after install, `ccl list` shows the row `claude-code-launcher-4` as live while this session runs.
- Constraints:
  - An exited row never takes a new session id (feature 0000130, REQ-002 AC-3).
  - The schema of `sessions.json` stays the same.
- Integrations: the Claude Code session files at `~/.claude/sessions/{pid}.json`, read only

## Architecture Layer
- Latency target: no new `ps` call. The revive uses the session files that `Reconcile` already reads.
- Availability target: not applicable
- Scalability target: not applicable
- Security: no authentication. No new process call and no new input.
- Data privacy: no regulated data
- Observability: none
- Cost boundary: not constrained

## Engineering Layer
- Stack: Go standard library, go-test, GitHub Actions on macOS, build target local
- Components:
  - `cli`: test setup only. `TestMain` sets `HOME` and `CLAUDE_CONFIG_DIR` to a temporary folder and checks the data folder. `newJobEnv` replaces `newLister`.
  - `registry`: `judge` and `Reconcile` revive a qualifying `exited` row. `External` lets only live rows hide a session id.
- Data ownership: `registry` owns `sessions.json` and writes the revived status
- Deployment: `scripts/install.sh` after the merge
- API versioning: no interface change

## Component Paths
- src/registry/
- src/cli/
- docs/

## Scope
- In:
  - the `cli` test isolation and its guard
  - the revive of an `exited` row
  - the external list rule for `exited` rows
- Out:
  - a manual repair of the real `sessions.json`, because the revive repairs `claude-code-launcher-4`
  - changes to `ccl restore` and the TUI
- Deferred: nothing deferred

## Assumptions
- A temporary `HOME` moves the ccl data folder on macOS - impact if wrong: the AC-2 guard fails the package.
- A resumed session keeps its pid and tty - impact if wrong: the row stays `exited`, as it does now.

## Risks
- A row revives for a session that a second row also holds (low likelihood, low impact). The most recently updated row wins, and the other stays `exited`.
- Other test packages may also read the real home folder (low likelihood, medium impact). AC-1 checks the whole `go test ./...` run.

## Dependencies
- Upstream: none
- Downstream: the `tui` and `cli` components read `Reconcile` and `External`
- Approved dependencies: none

## Active Skills
None

## Skill Map
| Requirement | Best-fit Skill | Rationale |
|-------------|----------------|-----------|
| REQ-001 - cli tests use a temporary home | ravintio-implement | Test setup change with one guard test |
| REQ-002 - an exited row returns for its own session | ravintio-implement | One function change with table tests |
| REQ-003 - only live rows hide an external session | ravintio-implement | One condition change with one test |

## Repo Instructions
- `agent-permissions.md`: never merge into `main`, commit on it, or force-push. The agent may commit, push, and raise PRs elsewhere.
- `grep-tests-before-moving-files.md`: before a step moves a source file, grep the test folders for its old path. This run moves no file.

## Confirmation
Human confirmed this design before proceeding: yes // Date and Time confirmed: 25 Dec 2026 @ 9:21 a.m. GMT
