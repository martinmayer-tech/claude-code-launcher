# Design - 0000130-resumed-sessions-show-once

## Feature
- Problem: a session that the human resumes inside a ccl window shows as two running rows.
- Adoption mode: standard-iterative
- Feature ID: 0000130-resumed-sessions-show-once
- Discovery: see `plan/current/discovery.md`

## Product Layer
- User stories:
  - US-001: As a user, I resume a conversation inside a ccl window, so that `ccl list` shows one row.
  - US-002: As a user, I resume inside a ccl window, so that status, waiting time, and `ccl resume` use the current conversation.
- Acceptance criteria confirmed: 4
- Constraints: the schema of `sessions.json` stays the same. The row takes a new value in `sessionId` only.
- Integrations: the Claude Code session files at `~/.claude/sessions/{pid}.json`, read only

## Architecture Layer
- Latency target: one extra `ps` call for each session file on each reconcile
- Availability target: deferred - recorded in scope
- Scalability target: deferred - recorded in scope
- Security: no authentication. The probe passes an integer pid to `ps` with no shell.
- Data privacy: no regulated data
- Observability: none
- Cost boundary: not constrained

## Engineering Layer
- Stack: Go standard library, go-test, GitHub Actions on macOS, build target local
- Components: `registry` holds the change. `cli` tests close the default session source.
- Data ownership: `registry` owns `sessions.json` and writes the new session id
- Deployment: none
- API versioning: a new option and interface, no breaking change

## Component Paths
- src/registry/
- src/cli/
- docs/

## Scope
- In: a pid probe and a tty match. `External` hides a matched file. `Reconcile` stores its session id.
- Out: a new key in `sessions.json`, the `ccl resume` command line, and the TUI
- Deferred: nothing deferred

## Assumptions
- A resume inside Claude Code keeps the process, its pid, and its tty - impact if wrong: no match, so the second row stays.
- `ps -o tty=,command= -p {pid}` gives the tty name and command line on macOS - impact if wrong: the probe returns an error and the match stops.

## Risks
- A claude started later on the reused tty of a live row takes that row's id (low likelihood, low impact). An exited row never takes an id.

## Dependencies
- Upstream: none
- Downstream: the `tui` and `cli` components read `External` and `Reconcile`
- Approved dependencies: none

## Active Skills
None

## Skill Map
| Requirement | Best-fit Skill | Rationale |
|-------------|----------------|-----------|
| REQ-001 - hide a session file on a ccl row's tty | ravintio-implement | One function with one test |
| REQ-002 - the row follows the session id | ravintio-implement | One function with one test |

## Repo Instructions
- `agent-permissions.md`: never merge into `main`, commit on it, or force-push. The agent may commit, push, and raise PRs elsewhere.
- `grep-tests-before-moving-files.md`: before a step moves a source file, grep the test folders for its old path. This step moves no file.

## Confirmation
Human confirmed this design before proceeding: draft-accepted (initiative) // Date and Time confirmed: 15 Dec 2026 @ 3:21 a.m. GMT
