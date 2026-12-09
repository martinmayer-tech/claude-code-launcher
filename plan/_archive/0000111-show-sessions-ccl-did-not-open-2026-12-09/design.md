# Design - 0000111-show-sessions-ccl-did-not-open

## Feature
- Problem: `ccl list` and the TUI list only the sessions that `ccl` opened. A Claude Code session that the human started by hand does not show.
- Adoption mode: standard-iterative
- Feature ID: 0000111-show-sessions-ccl-did-not-open
- Discovery: see `plan/current/discovery.md`

## Product Layer
- User stories:
  - US-001: As a `ccl` user, I see each live Claude Code session of a project in `ccl list` and the TUI
  - US-002: As a `ccl` user, I press `enter` on an external row in the TUI to bring its window forward
  - US-003: As a `ccl` user, I want `ccl` to refuse to close, remove, or resume a session it did not open
- Acceptance criteria confirmed: 1
- Constraints: macOS. Go standard library only for the new code (ADR-0000001). The step adds no key.
- Integrations: the session files that Claude Code writes at `~/.claude/sessions/{pid}.json`. The format is not a documented interface.

## Architecture Layer
- Latency target: deferred, recorded in scope. The read runs inside the 2-second refresh and touches a few small files and one `ps` call per `enter`.
- Availability target: not applicable to a local command
- Scalability target: not applicable
- Security: no auth. The reader decodes four fields and never prints or stores any other field of a session file. The `ps` call takes a pid that the reader decoded as an integer.
- Data privacy: a session file holds a working folder and a session id. `ccl` shows the folder only when it equals a project folder, and stores nothing.
- Observability: a refused action shows in the status line or as the command error
- Cost boundary: not constrained

## Engineering Layer
- Stack: Go, Bubble Tea v2, GitHub Actions. Build target: local
- Components: `registry` adds `External` and `Registry.External()`. It returns each live session file whose session id no entry holds. `cli` adds the project filter, the external rows of `ccl list` and `Backend.Sessions`, `Backend.FocusExternal(pid)`, and the `ccl close` refusal. `tui` adds `Session.External` and `Session.PID`, the `external` label, the `enter` call, and the refusals of `c`, `x`, and `r`.
- Data ownership: the `registry` component owns `sessions.json`. This step writes nothing to it. Claude Code owns the session files, and `registry` only reads them.
- Deployment: a local binary at `~/.local/bin/ccl`
- API versioning: not applicable

Reader: `Registry.External()` lists `~/.claude/sessions/*.json`. For each file it decodes `pid`, `sessionId`, `cwd`, and `status`. It skips a file in each of these cases:

- The file does not decode.
- `sessionId` or `cwd` is empty.
- The `pid` is not alive.
- An entry already holds the `sessionId`.

 A pid is alive when `kill(pid, 0)` returns no error or `EPERM`. The status is `waiting` when the file says `waiting`, and `running` otherwise. The result is in pid order.

Rows: `cli` keeps an external session only when its `cwd`, cleaned, equals a project path exactly. A `cwd` in a subfolder does not count. The row name is `external-{pid}`, and the repo is the `cwd`. A failure to read the folder or the projects adds no row and fails no command.

`ccl list`: external rows follow the registry rows. The text row ends with `external`. With `--json`, each row holds `"external": true`, and the registry rows hold no such field. `--prune` and the 7-day drop touch registry entries only.

TUI: `Backend.Sessions()` returns the external rows with `External` and `PID` set. The row shows the `external` label after the badge. `enter` calls `Backend.FocusExternal(pid)`. `c`, `x`, and `r` on an external row in the sessions pane show `{name} is a session ccl did not open. ccl cannot {close|remove|resume} it` and call nothing.

Window: `FocusExternal` runs `ps -o tty= -p {pid}`, lists the Terminal windows, and brings forward the window whose tty equals `/dev/{tty}` through `Focus`. No match returns an error that names the session.

`ccl close external-{pid}`: when the registry holds no such entry, the command returns `{name} is a session ccl did not open. ccl cannot close it`.

## Component Paths
- src/registry/
- src/cli/
- src/tui/
- docs/
- plan/

## Scope
- In: the reader, the external rows in `ccl list` and the TUI, `enter` on them, the refusals, tests, and docs
- Out: writing an external session to the registry, closing or resuming one, a `cwd` below a project folder, and a folder that no project holds
- Deferred: nothing

## Assumptions
- Claude Code keeps the four fields in `~/.claude/sessions/{pid}.json`. Impact if wrong: external rows do not show, and the rest of `ccl` works as before.
- The tty that `ps` reports for a pid matches the tty of its Terminal window. Impact if wrong: `enter` shows an error in the status line.

## Risks
- A stale session file with a reused pid shows as external (likelihood low, impact low). The row holds no write path, so it harms nothing.
- A Claude Code release changes the file format (likelihood medium, impact low). The reader skips a file it cannot decode.

## Dependencies
- Upstream: the `registry` and `terminal` components
- Downstream: none
- Approved dependencies: none

## Active Skills
None

## Skill Map
| Requirement | Best-fit Skill | Rationale |
|-------------|----------------|-----------|
| REQ-001 - external-reader | ravintio-implement | Go change in `registry`, with tests and docs |
| REQ-002 - external-rows-cli | ravintio-implement | Go change in `cli`, with tests and docs |
| REQ-003 - external-rows-tui | ravintio-implement | Interface and key changes in `tui`, with tests and docs |

## Repo Instructions
`agent-permissions.md`: the agent commits, pushes non-`main` branches, creates PRs, and polls CI. It never merges into `main`, never pushes or commits on `main`, and never force-pushes.

`grep-tests-before-moving-files.md`: before a step moves or renames a source file, grep every test folder for its old path.

## Confirmation
Human confirmed this design before proceeding: draft-accepted (initiative) // Date and Time confirmed: 09 Dec 2026 @ 05:12 a.m. GMT
