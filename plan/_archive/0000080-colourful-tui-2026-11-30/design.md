# Design - 0000080-colourful-tui

## Feature
- Problem: The TUI draws grey borders and plain rows. The selected row shows a `>` marker, and each status is plain text. The human asked for a more colourful TUI.
- Adoption mode: standard-iterative (signal: source in `src/` beside archives in `plan/_archive/`)
- Feature ID: 0000080-colourful-tui
- Discovery: see `plan/current/discovery.md` (raw discovery findings. Do not embed them here. This document records confirmed decisions only)

## Product Layer
- User stories:
  - US-001: As a launcher user, I see one consistent palette in a dark or light variant that fits my terminal.
  - US-002: As a launcher user, I see the version and the counts of projects and running sessions in a header.
  - US-003: As a launcher user, I see which pane has focus from its accent border.
  - US-004: As a launcher user, I see the selected row as a full-width highlight bar.
  - US-005: As a launcher user, I read each session status from a coloured badge.
  - US-006: As a launcher user, I see key names in the accent colour in the footer.
  - US-007: As a launcher user with `NO_COLOR` set, I see no colour and the same layout.
- Acceptance criteria confirmed: 10
- Constraints: `tui` imports no other component. No package `init` queries the terminal. `ccl motion off` stops every timer. `ccl --help` stays under 0.5 seconds.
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
  - `tui` (existing): `theme.go` holds every colour as a dark and a light variant and builds the styles. The model holds a theme, a dark flag, a version, and a no-colour flag. `view.go` and `layout.go` use the theme for the header, the borders, the highlight bar, the badges, and the footer.
  - `cli` (existing): `tui.Run` gains a version argument. `src/cli/tui.go` passes `Version`.
- Data ownership: the step owns no data.
- Deployment: the same `ccl` binary.
- API versioning: not applicable

### Decisions

- A `tone` holds a dark and a light colour. `theme.go` holds each tone, and `newTheme(dark, plain)` builds the styles. The pastel character colours become tones, so the light variant draws them darker.
- The model starts with the dark theme. `Init` batches `tea.RequestBackgroundColor`. A `tea.BackgroundColorMsg` sets the dark flag from `IsDark()` and rebuilds the theme and the footer help. No package `init` and no `New` call queries the terminal.
- `NO_COLOR`: `New` reads the variable. Any non-empty value turns on plain mode. `WithPlain(bool)` sets it for tests. In plain mode `screen` removes every colour code from the text and keeps bold and reverse. The highlight bar uses reverse. The layout stays the same, because badges keep their padding.
- The header is one line, then one blank line, so `paneTop` stays 2: `ccl {version} · {n} projects · {k} running`. The counts read the two lists and ignore the filter.
- The focused pane draws its border in the accent colour. The other pane draws it muted. The past and help views draw it in the accent colour.
- The selected row draws `> ` and the text on a full-width bar of the pane's inner width. The bar restores its background after each reset code that a face or a badge writes. The bar shows on the focused pane only, as the `> ` marker does today.
- A status badge is the status word padded by one space on each side. `running` draws on green, `waiting` on amber, `exited` on grey, and any other status on muted. The badge keeps the text and the width of the plain row.
- The footer takes the accent colour for key names and the muted colour for labels.
- `tui.Run(b, in, out, motion, version)` takes the version. A `WithVersion` option sets it. `ccl --help` never builds the model, so its timing does not change.
- `freeze` renders the dark and the light variants at 100 by 30 cells. The images go to `screenshots/` in the run archive.
- The changelog notes the change. No `Breaking:` line applies, because `tui.Run` is internal.

## Component Paths
- src/tui/
- src/cli/
- docs/
- plan/current/
- plan/backlog/
- plan/changelog/
- plan/_archive/
- ravintio-zero/

## Scope
- In: the theme, the header, the borders, the highlight bar, the badges, the footer, `NO_COLOR`, the background request, the docs, and the images
- Out: a new character, a change to any character frame, a palette setting, and any change to `tui.Backend`
- Deferred: none

## Assumptions
- Terminal answers the background colour request - impact if wrong: the TUI keeps the dark palette on a light terminal.
- A highlight bar written with a background colour shows in Terminal - impact if wrong: the selected row loses its bar and keeps the `> ` marker.

## Risks
- R-001: A face or badge reset code ends the highlight bar early. Likelihood medium, impact medium. Mitigation: the bar restores its background after each reset. A test checks the bar colour after a face.
- R-002: The header or the badge changes the row geometry that mouse clicks use. Likelihood low, impact medium. Mitigation: the header keeps its one line and one blank line, and badges keep their width. The existing click tests run unchanged.
- R-003: A glyph draws as a box in `freeze`. Likelihood low, impact low. Mitigation: pass a `--font.file` that holds the glyph, or note the gap in the PR.

## Dependencies
- Upstream: step 3 (animation), merged.
- Downstream: none.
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
Human confirmed this design before proceeding: yes (draft-accepted (initiative)) // Date and Time confirmed: 30 Nov 2026 @ 08:47 AM GMT
