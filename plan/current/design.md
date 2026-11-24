# Design - 0000012-list-close-sessions

## Feature
- Problem: The user cannot see the sessions that `ccl` opened. The user also cannot close one cleanly, so a session ends only when they quit its window by hand.
- Adoption mode: standard-iterative (signal: `plan/_archive/` holds six runs and `src/` holds their source)
- Feature ID: 0000012-list-close-sessions
- Discovery: see `plan/current/discovery.md` (raw discovery findings. Do not embed them here. This document records confirmed decisions only)

## Product Layer
- User stories:
  - US-001: As an operator, I run `ccl list`, so that I see each session and whether it still runs
  - US-002: As an operator, I run `ccl close {name}`, so that the session exits cleanly and its window closes
  - US-003: As an operator, I run `ccl close --all`, so that every session except the hub exits
  - US-004: As a maintainer, I need the terminal adapter to list windows and type a line, so that list and close work on real Terminal
- Acceptance criteria confirmed: 7
- Constraints: Standard library only. Every command supports `--json`. Minor bump from 0.6.0.
- Integrations: none

## Architecture Layer
- Latency target: deferred - recorded in scope
- Availability target: deferred - recorded in scope
- Scalability target: deferred - recorded in scope
- Security: no authentication and no authorisation. The CLI runs as the local user. The close sends text only to a tty that runs `claude` with the expected session id. It signals only the process ids that `ps` reports on that tty. The text typed is the fixed string `/exit`.
- Data privacy: no regulated data
- Observability: standard defaults. Errors go to stderr and the exit code carries the result.
- Cost boundary: not constrained

## Engineering Layer
- Stack: backend Go (standard library only). CI GitHub Actions on macOS. Build target local. No frontend, database, ORM, IaC, cloud, or compute.
- Components:
  - `sessions` - gains `list.go`, `close.go`, and `process.go`
  - `cli` - gains `src/cli/list.go` and `src/cli/close.go`
  - `terminal` - gains `List` and `Send`, two fixed AppleScript files, and a launcher cleanup by title
- Data ownership: `registry` owns `sessions.json`. `sessions` writes it only through the registry API.
- Decisions:
  - D-1: `close` takes a registry name only, with no prefix match.
  - D-2: The tty check passes when a `claude` process on the tty names the entry's session id. A `claude` process that names the session wins over any other process on the tty. Child processes such as MCP servers then never refuse a close. If none names the session, any other non-shell process refuses with `ErrWrongProcess`, and so does an entry with no tty. A tty that holds only shells (`login`, `zsh`, `bash`, `sh`, `fish`) means the session already ended. The close then skips `/exit` and closes the window.
  - D-3: The timeline runs `/exit`, waits 15 seconds, sends `SIGTERM`, then waits up to 10 more seconds. It polls every 500 milliseconds on an injected clock. A process that survives leaves the window open and the entry `running`, and the close fails with `ErrStillRunning`.
  - D-4: The close marks the entry `exited` and keeps the session id, the repo path, and the name.
  - D-5: `close --all` skips an entry with `Hub` set and an entry that is already `exited`. It continues after a failure and exits 1 if any session failed.
  - D-6: `terminal` gains `List` and `Send` on `AppleScript` and `Fake` as separate interfaces, so the `Terminal` interface keeps its two methods.
  - D-7: `sessions` holds its own process reader and session-id match. Importing `resume` would add a dependency from `sessions` to `resume`.
  - D-8: A close does not reconcile first. It checks the tty directly.
- Deployment: a local binary built with `go build`. No packaging in this step.
- API versioning: not applicable

## Component Paths
- src/sessions/
- src/cli/
- src/terminal/
- docs/
- plan/
- ./product.yml

## Scope
- In: `ccl list`, `ccl close {name}`, `ccl close --all`, the close state machine, and `List` and `Send` on the terminal adapter.
- Out: a prefix match in close, snapshot and restore, the hub flag, and the resume swap
- Deferred: none

## Assumptions
- Claude Code exits when it reads `/exit` on its terminal input - impact if wrong: every close takes the `SIGTERM` path after 15 seconds. The human-verified real-window check finds it.
- `ps -t {tty}` lists the `claude` process of a tab - impact if wrong: a live session reads as exited. The close then skips `/exit` and closes the window.

## Risks
- A close types into a tab that runs something else - likelihood low, impact high. The tty check refuses first.
- `SIGTERM` loses unsaved session state - likelihood low, impact medium. It runs only after 15 seconds of silence after `/exit`.
- A permission denial on Terminal automation - likelihood medium, impact low. `ccl list` reports `unknown` and `close` returns `ErrPermission`.

## Dependencies
- Upstream: steps 2 and 3 and step 5 (`terminal`, `registry`, `sessions`)
- Downstream: step 8 reuses the close path. Step 10 sets the hub flag that `--all` skips.
- Approved dependencies: none. From `initiative.md`.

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
Human confirmed this design before proceeding: draft-accepted (initiative) // Date and Time confirmed: 24 Nov 2026 @ 01:08 a.m. UTC
