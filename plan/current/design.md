# Design - 0000121-reopen-sessions-after-a-restart

## Feature
- Problem: after an unplanned restart, every session reads `exited` and the developer reopens each one by hand.
- Adoption mode: standard-iterative
- Feature ID: 0000121-reopen-sessions-after-a-restart
- Discovery: see `plan/current/discovery.md`
- Version: product 0.34.0 plus a minor bump, 0.35.0 to plan with

## Product Layer
- User stories:
  - US-001: As a developer, I want `ccl` to mark the sessions that a restart ended, so that I know what to reopen.
  - US-002: As a developer, I want to press `R` or run `ccl restore`, so that every marked session reopens.
- Acceptance criteria confirmed: 2 chart criteria, expanded in the requirements
- Constraints: no new key, no new dependency, the TUI runs no process
- Integrations: `sysctl -n kern.boottime`

## Architecture Layer
- Latency target: the boot time read runs only when a live entry turns `exited`
- Availability target: a failed boot time read marks nothing
- Scalability target: not constrained
- Security: local, single user. `sysctl` takes fixed arguments and no caller value.
- Data privacy: no regulated data
- Observability: the TUI status line and one `ccl restore` line per session
- Cost boundary: not constrained

## Engineering Layer
- Stack: Go, standard library, Bubble Tea v2, `go test`, GitHub Actions, build target local
- Components:
  - `registry`: stores `endedAtRestart`, reads the boot time behind an interface, and sets the flag in `Reconcile`
  - `resume`: clears the flag when a resume records the session
  - `lifecycle`: lets a caller run work under the job lock
  - `cli`: reopens the flagged sessions for `ccl restore` and the TUI, and marks them in `ccl list`
  - `tui`: shows the status line at the first load and ignores `R` while one runs
- Data ownership: registry -> `sessions.json`
- Deployment: one local binary
- API versioning: `SchemaVersion` stays 1

## Component Paths
- src/registry/
- src/resume/
- src/lifecycle/
- src/cli/
- src/tui/
- docs/

## Scope
- In: the flag, the status line, `R`, `ccl restore`, `ccl list`
- Out: a new key, a reopen at login, external sessions
- Deferred: nothing

## Assumptions
- With 1 flagged session, the status line uses the singular (`1 session ... reopen it`). Impact if wrong: one text change.
- `ccl restore` exits non-zero when a flagged session does not reopen, as it does for a failed job. Impact if wrong: a script sees exit 1.

## Risks
- If the first reconcile after a reboot cannot list windows, the entry reads `unknown` and gets no flag. Likelihood low, impact medium.
- An older `ccl` that rewrites `sessions.json` drops the flag. Likelihood low, impact low.
- Two `R` runs at once could reopen a session twice. The job lock stops it. Likelihood low, impact medium.

## Dependencies
- Upstream: `sysctl`
- Downstream: none
- Approved dependencies: none (initiative chart row for step 3)

## Active Skills
None

## Skill Map
| Requirement | Best-fit Skill | Rationale |
|-------------|----------------|-----------|
| REQ-001 - mark ended sessions | ravintio-implement | registry TDD loop |
| REQ-002 - reopen them | ravintio-implement | cli and tui TDD loop |

## Repo Instructions
- `agent-permissions.md`: the agent commits, pushes, and raises PRs without asking, and never touches `main`.
- `grep-tests-before-moving-files.md`: grep the tests before a source file moves.

## Confirmation
Human confirmed this design before proceeding: draft-accepted (initiative) // Date and Time confirmed: 10 Dec 2026 @ 10:37 PM UTC
