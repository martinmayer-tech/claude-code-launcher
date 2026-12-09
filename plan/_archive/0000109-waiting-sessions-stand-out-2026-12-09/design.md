# Design - 0000109-waiting-sessions-stand-out

## Feature
- Problem: a waiting session shows only a badge and a pose in the right pane. A human who views the project list or works in another window does not learn that Claude Code waits.
- Adoption mode: standard-iterative
- Feature ID: 0000109-waiting-sessions-stand-out
- Discovery: see `plan/current/discovery.md`

## Product Layer
- User stories:
  - US-001: As a `ccl` user, I see a marker and a count on a project row with a waiting session. The footer shows the total. I find the waiting sessions at a glance
  - US-002: As a `ccl` user, I get one macOS notification when a session changes to `waiting`, so that I learn of it from another window
  - US-003: As a `ccl` user, I run `ccl notify on` or `ccl notify off`, so that I control the notification
- Acceptance criteria confirmed: 2
- Constraints: macOS. Go standard library only for the new code (ADR-0000001). No new key.
- Integrations: `/usr/bin/osascript` with `display notification`

## Architecture Layer
- Latency target: deferred, recorded in scope. The notification call runs in a Bubble Tea command, so it never blocks a key press.
- Availability target: not applicable to a local command
- Scalability target: not applicable
- Security: no auth. The title and text reach the script through `on run argv`, and the script source holds no value from the caller (ADR-0000005).
- Data privacy: no regulated data. The text holds a session name and a project name.
- Observability: a failed notification shows in the status line
- Cost boundary: not constrained

## Engineering Layer
- Stack: Go, Bubble Tea v2, AppleScript, GitHub Actions. Build target: local
- Components: `projects` adds `Store.Notify()` and `Store.SetNotify(on)` over a `notify` file beside the `motion` file. `tui` adds `Backend.NotifyEnabled() bool` and `Backend.Notify(title, text string) error`, a waiting marker and count on each project row, and `{n} waiting` in the footer. `cli` adds `ccl notify [on|off]`, its help page, and the backend methods.
- Data ownership: the `projects` component owns the `notify` file. `off` means off, and a missing file or any other text means on.
- Deployment: a local binary at `~/.local/bin/ccl`
- API versioning: not applicable

Detection: `setSessions` compares each session with `m.last`. A session counts as a change when the last refresh held it in another status and the new refresh holds it as `waiting`. The first load sets `m.last` and sends none. A session that stays `waiting` sends none. The detection runs with motion on or off.

Sending: after a refresh that finds changes, the model returns one command. The command asks `Backend.NotifyEnabled()` and, if true, calls `Backend.Notify(title, text)` once per changed session. The title is `ccl` and the text names the session and its project, as `Session alpha in project api waits for you`. A session in no project names only the session. An error shows in the status line.

The `cli` backend runs `/usr/bin/osascript` through a package variable that tests swap. The script is a fixed text in the source with `on run argv`. It holds no value from the caller, so ADR-0000005 holds. `NotifyEnabled` reads the `notify` file on each call, so `ccl notify off` in another terminal takes effect at once.

Project rows: a row with `n` waiting sessions shows `! n` before the session count, in the waiting tone. Footer: when the total is above 0, the footer ends with `{n} waiting`. The key list drops keys to make room and keeps the last two.

## Component Paths
- src/projects/
- src/tui/
- src/cli/
- docs/
- plan/

## Scope
- In: the `notify` file and its two methods, `ccl notify` and its help, and the two backend methods
- In: the change detection, the row marker, the footer total, tests, and docs
- Out: a sound, a Dock badge, a click action, a notification for another status, and sessions that `ccl` did not open
- Deferred: nothing

## Assumptions
- `osascript -e` with `on run argv` receives trailing arguments as argv. Impact if wrong: the notification text is empty, and a test of the real call finds it.
- macOS shows a notification from `osascript` once the human allows Script Editor notifications. Impact if wrong: the call succeeds and nothing shows, and the status line cannot tell.

## Risks
- A text that starts with a dash could read as an `osascript` option (likelihood low, impact low). The call passes `--` before the arguments, so the option list ends.
- A burst of sessions that change at once sends one notification each (likelihood low, impact low). The human can turn the setting off.

## Dependencies
- Upstream: the `projects` component, and `/usr/bin/osascript`
- Downstream: none
- Approved dependencies: none

## Active Skills
None

## Skill Map
| Requirement | Best-fit Skill | Rationale |
|-------------|----------------|-----------|
| REQ-001 - notify-setting | ravintio-implement | Go change in `projects` and `cli`, with tests and docs |
| REQ-002 - backend-notify | ravintio-implement | Interface change in `tui` and implementation in `cli`, with tests and docs |
| REQ-003 - waiting-marker | ravintio-implement | View change in `tui`, with tests and docs |
| REQ-004 - waiting-notification | ravintio-implement | Change detection in `tui`, with tests and docs |

## Repo Instructions
`agent-permissions.md`: the agent commits, pushes non-`main` branches, creates PRs, and polls CI. It never merges into `main`, never pushes or commits on `main`, and never force-pushes.

`grep-tests-before-moving-files.md`: before a step moves or renames a source file, grep every test folder for its old path.

## Confirmation
Human confirmed this design before proceeding: draft-accepted (initiative) // Date and Time confirmed: 09 Dec 2026 @ 04:17 a.m. GMT
