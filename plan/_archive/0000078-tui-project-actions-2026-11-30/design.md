# Design - 0000078-tui-project-actions

## Feature
- Problem: The TUI acts on a project with only `o` and `r`. The human leaves it to add, remove, rename, or set Remote Control.
- Adoption mode: standard-iterative (signal: source in `src/` beside archives in `plan/_archive/`)
- Feature ID: 0000078-tui-project-actions
- Discovery: see `plan/current/discovery.md` (raw discovery findings. Do not embed them here. This document records confirmed decisions only)

## Product Layer
- User stories:
  - US-001: As a launcher user, I see a project's details beside the list, so that I read it unopened.
  - US-002: As a launcher user, I act on a project with one key, so that I never leave the TUI.
  - US-003: As a launcher user, I run `ccl project rename {old} {new}`, so that the CLI matches the TUI.
  - US-004: As a launcher user, I filter the list and read every key, so that a long list stays usable.
  - US-005: As a launcher user, I click a row and scroll the wheel, so that I use the TUI without the keyboard.
- Acceptance criteria confirmed: 8
- Constraints: `tui` imports no other component. No package `init` queries the terminal. Removing a project leaves its sessions running, and the confirmation says so.
- Integrations: none

## Architecture Layer
- Latency target: deferred - recorded in scope
- Availability target: deferred - recorded in scope
- Scalability target: deferred - recorded in scope
- Security: No new auth. `AddProject` runs the same trust check as `ccl project add`. Data classification: none.
- Data privacy: no regulated data
- Observability: standard defaults
- Cost boundary: not constrained

## Engineering Layer
- Stack: Go 1.27 / none / none / none / none / none / none / GitHub Actions / local build
- Components:
  - `tui` (existing): `Backend` gains `AddProject(path, name)`, `RemoveProject(name)`, `RenameProject(old, new)`, and `SetRemoteControl(name, on)`. Each returns a one-line result. The model gains two panes, a prompt mode that uses a small `field` type, a remove confirmation, a filter, a help view, and mouse handling. The footer shows the keys of the focused pane.
  - `projects` (existing): `Store.Rename(old, new)` renames the project folder in place. It returns `ErrNotFound`, `ErrExists`, or `ErrInvalidName`.
  - `cli` (existing): `ccl project rename {old} {new}`, its help page, and the four new `tuiBackend` methods.
- Data ownership: `projects` owns the project folders. The step owns no new data.
- Deployment: the same `ccl` binary.
- API versioning: not applicable

### Decisions

- Two panes join side by side at 80 columns or more and stack below 80. A width of 0, before the first size message, counts as 100.
- The session count of a project is the number of sessions whose `Repo` equals the project's `Path`.
- The right pane lists the selected project's sessions first. Sessions that match no project follow under an `Other sessions` heading, so every session stays visible. One cursor spans both groups and `c` closes the one under it.
- `tab` moves focus between the panes. `esc` clears the filter, closes the help view, or cancels a prompt or a confirmation.
- `a` opens a path prompt, then a name prompt filled with the folder's base name. `e` opens a name prompt filled with the current name. Both show the backend error in the status line and write nothing on error.
- `d` shows `remove {name}? y confirms, any other key cancels. Its sessions keep running.` One `y` removes the project.
- `t` calls `SetRemoteControl` with the opposite of the current setting. It asks no confirmation.
- `/` starts a filter prompt. Each key narrows the list, matching the name by case-insensitive substring. `enter` keeps the filter and returns to the list. `esc` clears it.
- `?` toggles the full help view. It lists every key, including `s`, `R`, and `u`.
- The mouse mode is cell motion. A left click inside a pane focuses it, and a click on a row selects that row. The wheel moves the cursor of the pane under the pointer. Hit tests use the same row geometry as the view.
- Deviation: the prompt uses a `field` type in `src/tui/field.go`. `charm.land/bubbles/v2/textinput` imports `github.com/atotto/clipboard`, a module that `go.sum` lacks. The step takes no unlisted module. The chart row for `textinput` stays unused.
- `ccl project rename` prints `Renamed project {old} to {new}.` and returns `{"renamed": ..., "name": ...}` in JSON mode.
- `Store.Rename` uses `os.Rename` on the folder. Registry entries hold the project path and not its name, so a rename leaves sessions intact.
- `freeze` renders the captured frames at 100 by 30 cells. `captureStates` in `capture_test.go` gains the new states.
- A `Breaking:` line in the changelog notes the changed footer and the `ccl project` usage line.

## Component Paths
- src/tui/
- src/projects/
- src/cli/
- docs/
- plan/current/
- plan/backlog/
- plan/changelog/
- plan/_archive/
- ravintio-zero/

## Scope
- In: the layout, the project keys, the prompts, the confirmation, the filter, the help view, the mouse, `Store.Rename`, `ccl project rename`, the docs, and the images
- Out: a character for each project, colour changes, a confirmation for rename or Remote Control, and closing sessions when the human removes a project
- Deferred: none

## Assumptions
- Nobody else uses the footer or the `ccl project` usage line - impact if wrong: a script that parses them breaks. The chart accepts the break.
- A project's sessions match it by folder path. A session opened for a symlinked path may not match - impact if wrong: the session appears under `Other sessions`.

## Risks
- R-001: Click rows drift from the drawn rows. Likelihood medium, impact low. Mitigation: one geometry function serves the view and the hit test, and a test clicks each row.
- R-002: The `textinput` package would add a module that the chart does not list. Likelihood high, impact low. Mitigation: the step uses a small `field` type and starts no blink timer.
- R-003: A glyph draws as a box in `freeze`. Likelihood medium, impact low. Mitigation: pass a `--font.file` that holds the glyph, or note the gap in the PR.

## Dependencies
- Upstream: step 1 (`project add` saves config only), merged.
- Downstream: steps 3 and 4 build on the two-pane layout.
- Approved dependencies: `freeze` v0.2.2 at `~/go/bin/freeze` (dev tool, not linked into `ccl`)

## Active Skills
None

## Skill Map
| Requirement | Best-fit Skill | Rationale |
|-------------|----------------|-----------|
| Every requirement | ravintio-implement | The step is Go code with tests and docs. |

## Repo Instructions
- Agent permissions: standing grants and limits for commit, push, PR, squash merge, and branch deletion.
- Grep the tests before you move a file: grep `src/*/tests` and `ravintio-zero/tests` for the old path before a move.

## Confirmation
Human confirmed this design before proceeding: yes (draft-accepted (initiative)) // Date and Time confirmed: 30 Nov 2026 @ 07:49 AM GMT
