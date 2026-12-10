# Design - 0000120-waiting-sessions-show-how-long

## Feature

- Problem: the human cannot tell which waiting session has waited longest.
- Adoption mode: standard-iterative
- Feature ID: 0000120-waiting-sessions-show-how-long
- Version: 0.34.0 for planning (minor). The merge queue sets the released version.
- Discovery: see `plan/current/discovery.md`

## Product Layer

- User stories:
  - US-001: As the human, I see how long each waiting session has waited in the TUI, so that I answer the oldest first.
  - US-002: As the human, I read the wait time in `ccl list` and its JSON, so that a script can sort by it.
  - US-003: As the human, I see the wait time of an external session, so that no waiting session hides its age.
- Acceptance criteria confirmed: 4
- Constraints: no new key, no new dependency, no change to `sessions.json`
- Integrations: the Claude Code session files at `~/.claude/sessions/{pid}.json`, read only

## Architecture Layer

- Latency target: the wait time adds no file read and no process run to a refresh.
- Availability target: deferred - recorded in scope
- Scalability target: deferred - recorded in scope
- Security: the registry decodes one more field, `statusUpdatedAt`, which is a number. No other field reaches `ccl`.
- Data privacy: no regulated data
- Observability: standard defaults
- Cost boundary: not constrained

## Engineering Layer

- Stack: Go, no database, GitHub Actions, local build target
- Components:
  - `registry`: decodes `statusUpdatedAt` into `External.StatusUpdatedAt` as Unix milliseconds
  - `tui`: holds `Session.WaitingSince`, formats the wait text, and draws it in the waiting badge
  - `cli`: fills `WaitingSince`, shows the same text in `ccl list`, and adds `waitingSince` to the JSON
- Data ownership: `registry` owns `sessions.json`. This feature adds no field to it.
- Deployment: the same single binary
- API versioning: not applicable

Where the wait starts:

- For a `ccl` session, the start is the entry's `updatedAt`.
- For an external session, the start is `statusUpdatedAt`.

A session with no known start reads `waiting` with no time. A missing or unreadable `statusUpdatedAt` keeps the session in the list.

The text is `waiting <1m`, then `waiting 12m`, `waiting 3h`, and `waiting 2d`, rounded down. A start in the future reads `waiting <1m`. The function lives in `tui`, because `cli` imports `tui` and `tui` imports no component.

## Component Paths

- src/registry/
- src/tui/
- src/cli/
- docs/user-guide.md
- docs/adr/

## Scope

- In: the wait time in the TUI and `ccl list`, and `waitingSince` in the JSON
- Out: sorting by wait time, changes to the notification or the footer count, new keys
- Deferred: none

## Assumptions

- Nothing rewrites a waiting entry in `sessions.json`. If something does, the wait time restarts. A changed tty is one such case.
- `statusUpdatedAt` is the time of the last status change. If Claude Code changes its meaning, an external wait time reads wrong.

## Risks

- A Claude Code release renames `statusUpdatedAt`. Likelihood low, impact low: an external row reads `waiting` with no time.

## Dependencies

- Upstream: the Claude Code session files
- Downstream: none
- Approved dependencies: none

## Active Skills

None

## Skill Map

| Requirement | Best-fit Skill | Rationale |
|-------------|----------------|-----------|
| REQ-001 - external-start | ravintio-implement | Go code with a unit test |
| REQ-002 - tui-wait-time | ravintio-implement | Go code with a unit test |
| REQ-003 - list-wait-time | ravintio-implement | Go code with a unit test |

## Repo Instructions

- `agent-permissions.md`: the standing grants. Never merge or push to `main`, and never force-push.
- `grep-tests-before-moving-files.md`: grep the test folders before a file move or rename.

## Confirmation

Human confirmed this design before proceeding: draft-accepted (initiative) // Date and Time confirmed: 10 Dec 2026
