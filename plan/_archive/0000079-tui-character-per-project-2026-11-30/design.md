# Design - 0000079-tui-character-per-project

## Feature
- Problem: Each TUI character loops two or three one-line frames. Every running session shows the same happy Mochi, and the characters show no body or pose.
- Adoption mode: standard-iterative (signal: source in `src/` beside archives in `plan/_archive/`)
- Feature ID: 0000079-tui-character-per-project
- Discovery: see `plan/current/discovery.md` (raw discovery findings. Do not embed them here. This document records confirmed decisions only)

## Product Layer
- User stories:
  - US-001: As a launcher user, I see each character blink, glance, bounce, yawn, and stretch, so that the rows feel alive.
  - US-002: As a launcher user, I see Mochi fall asleep, wake, and wave when a session changes status.
  - US-003: As a launcher user, I see the rows move out of step.
  - US-004: As a launcher user, I see the selected session's character as a larger sprite in the right pane.
  - US-005: As a launcher user, I see more Hamu store and free frames and more Piyo hatch frames.
- Acceptance criteria confirmed: 7
- Constraints: `tui` imports no other component. No package `init` queries the terminal. `ccl motion off` stops every timer. The sprite hides below 24 rows or 80 columns.
- Integrations: none

## Architecture Layer
- Latency target: deferred - recorded in scope
- Availability target: deferred - recorded in scope
- Scalability target: deferred - recorded in scope
- Security: No new auth and no new input. Data classification: none.
- Data privacy: no regulated data
- Observability: standard defaults
- Cost boundary: not constrained

## Engineering Layer
- Stack: Go 1.27 / none / none / none / none / none / none / GitHub Actions / local build
- Components:
  - `tui` (existing): `characters.go` holds each character as a list of poses. A pose pairs the one-line face with a multi-line sprite. `sprites.go` builds the sprite poses. The model gains a height, a burst counter, a transition table, and a sprite block in the right pane.
- Data ownership: the step owns no data.
- Deployment: the same `ccl` binary.
- API versioning: not applicable

### Decisions

- Queue item `step-3-more-animation` replaces the chart's `Cast` row. The step adds no character, and no character per project.
- A character is a list of poses plus a set of idle actions. A pose is a one-line face and a sprite of 5 lines by 15 columns. Faces and sprites share one index, so one timeline drives both.
- Running Mochi keeps the 3 second blink timer. Each firing starts a burst. Each row picks an action from the set of blink, bounce, glance, yawn, and stretch. A hash of the session name and the beat count makes the pick. A row also delays its start by 0 or 1 tick, from the same hash. The animation timer plays the burst and stops after it, as ADR-0000029 requires.
- Sleepy and dizzy Mochi loop on the animation timer with more frames. The loop ends each cycle with an idle action that a hash of the session name and the cycle number picks. The row's start in the loop is offset by the hash, so the rows move out of step.
- A status change plays a transition on that session's row for a few ticks. Running to waiting plays falling asleep. Waiting to running plays waking. Any change to exited plays the wave. The model compares each refresh with the last status of the session. The first load plays none. With motion off, none plays.
- Hamu (store and free) and Piyo (egg and chick) gain frames. Their loops are longer and the sprite pose follows the face.
- The right pane shows one sprite above the details. It shows the Hamu or Piyo sprite while that action runs. Otherwise it shows the sprite of the session under the cursor, drawn from its status, burst, or transition. It shows nothing with no selection. It also shows nothing below 24 rows or 80 columns, or before the first size message.
- Session rows keep the one-line face. The face column width stays the width of the widest first frame.
- `ccl motion off` keeps every face and sprite on its first pose.
- Glyphs: the sprites use ASCII and the glyphs the faces already use. Terminal and the `freeze` font draw them at the width `go-runewidth` measures.
- `freeze` renders the captured frames at 100 by 30 cells. `captureStates` gains the new frames and the sprite pane.
- The changelog notes the change. No `Breaking:` line applies.

## Component Paths
- src/tui/
- docs/
- plan/current/
- plan/backlog/
- plan/changelog/
- plan/_archive/
- ravintio-zero/

## Scope
- In: more frames, idle actions, transitions, row offsets, sprites, the sprite pane, the docs, and the images
- Out: a new character, a character for each project, colour changes, and any change to `tui.Backend`
- Deferred: none

## Assumptions
- A screen of 24 rows and 80 columns holds the sprite and the lists. Impact if wrong: the sprite pushes a session row off the screen. The sprite hides below that size.
- Terminal draws the glyphs that the existing faces use - impact if wrong: a sprite shows a box. The sprites use only those glyphs and ASCII.

## Risks
- R-001: Sprite lines change the row geometry that mouse clicks use. Likelihood medium, impact medium. Mitigation: the sprite lives in `rightContent`, so each session row's line index includes it. A test clicks a row with the sprite shown.
- R-002: A glyph draws as a box in `freeze`. Likelihood medium, impact low. Mitigation: pass a `--font.file` that holds the glyph, or note the gap in the PR.
- R-003: More timers wake the program too often. Likelihood low, impact low. Mitigation: the burst and the transitions run on the existing animation timer, which stops when nothing animates.

## Dependencies
- Upstream: step 2 (two-pane layout), merged.
- Downstream: step 4 adds colour to the same views.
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
Human confirmed this design before proceeding: yes (draft-accepted (initiative)) // Date and Time confirmed: 30 Nov 2026 @ 08:20 AM GMT
