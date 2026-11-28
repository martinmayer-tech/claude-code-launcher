# Design - 0000055-tui-animated-characters

## Feature
- Problem: The TUI shows each session's state as text, so the human can't read the state at a glance.
- Adoption mode: standard-iterative (signal: source in `src/` beside archives in `plan/_archive/`)
- Feature ID: 0000055-tui-animated-characters
- Discovery: see `plan/current/discovery.md` (raw discovery findings. Do not embed them here. This document records confirmed decisions only)

## Product Layer
- User stories:
  - US-001: As a launcher user, I see a character beside each session that shows its state, so that I read the state at a glance.
  - US-002: As a launcher user, I see the characters move while a session opens, closes, or fails, so that the screen feels alive.
  - US-003: As a launcher user, I turn motion off with `--no-motion` or a `motion` setting, so that the screen stays still.
  - US-004: As a launcher user, I see every frame of a character at the same width, so that the rows don't jump.
- Acceptance criteria confirmed: 3
- Constraints: The `tui` package imports no other package of the repo. The step adds no Go module. `ccl --help` and `--json` keep their meaning.
- Integrations: none

## Architecture Layer
- Latency target: deferred - recorded in scope
- Availability target: deferred - recorded in scope
- Scalability target: deferred - recorded in scope
- Security: No new auth. The setting file holds the text `on` or `off`. Data classification: a local display preference.
- Data privacy: no regulated data
- Observability: standard defaults
- Cost boundary: With no animating character, the model schedules no animation tick.

## Engineering Layer
- Stack: Go 1.27 / none / none / none / none / none / none / GitHub Actions / local build
- Components:
  - `tui` (existing): characters, frame lists, two animation timers, and a motion option.
  - `projects` (existing): the `motion` setting file next to the `projects/` folder.
  - `cli` (existing): `--no-motion`, the `ccl motion` command, and the motion value that it passes to `tui.Run`.
- Data ownership: `projects` owns the `motion` file at `~/Library/Application Support/ccl/motion`. The `tui` component owns no data.
- Deployment: the same `ccl` binary.
- API versioning: not applicable

### Decisions

- Characters live in `src/tui/characters.go` as frame lists. A frame list gives every motion in the cast, so the step links no `harmonica` module. Neko trots by changing the left padding of one fixed-width lane.
- Every character pads its frames with spaces to the width of its widest frame. The padding uses `lipgloss.Width`. A test measures each frame with `go-runewidth` under a non-East-Asian condition. A glyph that disagrees gets swapped for one that keeps the width.
- Two timers drive motion. A slow blink timer fires every 3 seconds while a session runs. A fast animation timer fires every 400 ms while a character animates. Neither runs with motion off, and each runs at most once at a time.
- A character animates while a session is dizzy or sleepy, a project opens, a snapshot or restore runs, or a closed session waves.
- State mapping: `running` shows happy Mochi, `window-lost` and `unknown` show dizzy Mochi, and `exited` shows sleepy Mochi. Open shows Neko on the project row. Snapshot shows Hamu storing and restore shows Hamu releasing, in the status line. A successful close shows the bye wave on a ghost row for 4 animation ticks, with the last tick dimmed.
- `--no-motion` is a flag on `ccl tui` and on `ccl` with no other argument. The `motion` file holds `off` to turn motion off. A missing file or any other text means on. `ccl motion on|off` writes it, and `ccl motion` prints the current value.
- With motion off, characters show their first frame and no timer starts. The 2-second session refresh stays.
- `tui.Run` takes a motion flag. The `cli` component computes it from the flag and the setting.
- `go-runewidth` becomes a direct requirement of `go.mod`, because a test imports it. It already links as an indirect module, so the build gains no module. `TestReq004GoModHasNoRequireLine` allows it.

## Component Paths
- src/tui/
- src/cli/
- src/projects/
- docs/
- ./product.yml
- ./go.mod
- ./go.sum
- ./THIRD_PARTY_LICENSES.md
- ./README.md
- plan/current/
- plan/backlog/
- plan/changelog/
- ravintio-zero/

## Scope
- In: the cast (three Mochi faces, Neko, Hamu, and the bye wave), the two timers, `--no-motion`, the `motion` setting, `ccl motion`, and the docs
- Out: a new Go module, changes to the Remote Control setting, hub removal (step 5)
- Deferred: Piyo the chick waits for a TUI key that runs `ccl update`. A waiting-for-input state waits for a registry status that reports it. Until then sleepy Mochi shows an exited session.

## Assumptions
- Terminal.app draws each chosen glyph at the width that `go-runewidth` reports - impact if wrong: a row shifts by one column.
- The registry keeps an exited session in the list after a close - impact if wrong: the ghost row carries the wave.

## Risks
- R-001: A kaomoji glyph measures differently in `go-runewidth` and in Terminal. Likelihood medium, impact low. Mitigation: pad each character to one width and swap a glyph that fails the width test.
- R-002: Animation timers keep the program busy when idle. Likelihood low, impact low. Mitigation: start a timer only while a character animates, and test the idle case.
- R-003: Coverage can fall below the 80% gate. Likelihood low, impact medium. Mitigation: test the model with fakes.

## Dependencies
- Upstream: `projects`, `registry`
- Downstream: none
- Approved dependencies: none. The chart lists `github.com/charmbracelet/harmonica` v0.2.0 as a fallback, and the step doesn't use it.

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
Human confirmed this design before proceeding: yes (draft-accepted (initiative)) // Date and Time confirmed: 28 Nov 2026 @ 01:26 PM GMT
