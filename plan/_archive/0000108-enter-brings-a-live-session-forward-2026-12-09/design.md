# Design - 0000108-enter-brings-a-live-session-forward

## Feature
- Problem: `enter` on a running session in the TUI opens one more session, so the human hunts through Terminal windows to reach a live one.
- Adoption mode: standard-iterative
- Feature ID: 0000108-enter-brings-a-live-session-forward
- Discovery: see `plan/current/discovery.md`

## Product Layer
- User stories:
  - US-001: As a `ccl` user, I press `enter` on a running or waiting session, so that its Terminal window comes to the front
  - US-002: As a `ccl` user, I press `enter` on an ended session, so that the status line tells me to press `r` to resume
- Acceptance criteria confirmed: 2
- Constraints: macOS. Go standard library only for the new code (ADR-0000001). No new key.
- Integrations: Terminal.app, through a fixed AppleScript file run by `osascript` (ADR-0000005)

## Architecture Layer
- Latency target: deferred, recorded in scope. The call runs one `osascript` process, as `Close` does.
- Availability target: not applicable to a local command
- Scalability target: not applicable
- Security: no auth. The window id reaches the script through argv only and passes `checkWindowID` first. The script source holds no value.
- Data privacy: no regulated data. The step reads the registry and writes nothing.
- Observability: the status line shows the result or the error
- Cost boundary: not constrained

## Engineering Layer
- Stack: Go, Bubble Tea v2, AppleScript, GitHub Actions. Build target: local
- Components: `terminal` adds `Focus(ctx, Window) error` to `Terminal`, `focus.applescript`, `AppleScript.Focus`, and `Fake.Focus`. `tui` adds `Backend.Focus(name string) (string, error)` and splits `enter` from `o`. `cli` implements `Backend.Focus`.
- Data ownership: the `registry` component keeps `sessions.json`. This step only reads it.
- Deployment: a local binary at `~/.local/bin/ccl`
- API versioning: not applicable

`focus.applescript` takes one argument, the window id. It finds the window by id as `close.applescript` does, sets its index to 1, and activates Terminal. A missing window raises an error, which `AppleScript.Focus` returns and the TUI shows in the status line. `Fake.Focus` records the window id and returns `ErrWindowNotFound` for an unknown window.

Key handling: the `Open` binding keeps only `o`. In the sessions pane, `enter` on a `running` or `waiting` session calls `Backend.Focus(name)`. On any other status, it sets the status line to name the session and `r`, and calls nothing. With no session under the cursor, it shows `no session selected`. In the projects pane, `enter` still calls `Backend.Open`. The footer of the sessions pane lists `enter` as focus. A click selects a row and brings no window forward.

`cli` implements `Backend.Focus` by reading the registry entry by name and refusing an entry with no window id. It then calls `Terminal.Focus` with that window. The `tui` component runs no process.

## Component Paths
- src/terminal/
- src/tui/
- src/cli/
- docs/
- plan/

## Scope
- In: `Focus` on `terminal`, `Backend.Focus`, the `enter` split, the footer and help text, the `cli` implementation, tests, and docs
- Out: a click that focuses, any change to `o` or to `enter` in the projects pane, and sessions that `ccl` did not open
- Deferred: nothing

## Assumptions
- Setting `index of window to 1` and `activate` raises a Terminal window across Spaces. Impact if wrong: the window changes order but may stay off screen, and the status line still reports success.
- The registry entry holds the Terminal window id of a live session. Impact if wrong: `Focus` returns an error and the status line shows it.

## Risks
- The first `osascript` call may trigger the macOS automation prompt (likelihood low, impact low). `ccl` already holds the grant for `close` and `list`.
- A reconcile may mark a window `window-lost` between the key press and the call (likelihood low, impact low). The call returns an error and the status line shows it.

## Dependencies
- Upstream: the `registry` and `terminal` components, and Terminal.app
- Downstream: none
- Approved dependencies: none

## Active Skills
None

## Skill Map
| Requirement | Best-fit Skill | Rationale |
|-------------|----------------|-----------|
| REQ-001 - terminal-focus | ravintio-implement | Go and AppleScript change in `terminal`, with tests and docs |
| REQ-002 - backend-focus | ravintio-implement | Interface change in `tui` and implementation in `cli`, with tests and docs |
| REQ-003 - enter-key | ravintio-implement | Key handling change in `tui`, with tests and docs |

## Repo Instructions
`agent-permissions.md`: the agent commits, pushes non-`main` branches, creates PRs, and polls CI. It never merges into `main`, never pushes or commits on `main`, and never force-pushes.

`grep-tests-before-moving-files.md`: before a step moves or renames a source file, grep every test folder for its old path.

## Confirmation
Human confirmed this design before proceeding: draft-accepted (initiative) // Date and Time confirmed: 09 Dec 2026 @ 03:58 a.m. GMT
