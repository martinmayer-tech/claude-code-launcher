# Design - 0000065-tui-bubbletea-v2

## Feature
- Problem: Package `init` in `bubbletea` v1 sends an OSC 11 colour query. A terminal that doesn't answer delays every `ccl` command by 5 seconds.
- Adoption mode: standard-iterative (signal: source in `src/` beside archives in `plan/_archive/`)
- Feature ID: 0000065-tui-bubbletea-v2
- Discovery: see `plan/current/discovery.md` (raw discovery findings. Do not embed them here. This document records confirmed decisions only)

## Product Layer
- User stories:
  - US-001: As a launcher user, I run any `ccl` command in a terminal that doesn't answer colour queries, so that the command starts at once.
  - US-002: As a launcher user, I see the same layout in the TUI after the upgrade, so that nothing changes by surprise.
  - US-003: As a reviewer, I compare images of each TUI state before and after the change, so that I check the layout.
- Acceptance criteria confirmed: 3
- Constraints: Every model test assertion stays. The step adds no alias, because nobody else uses `ccl` yet.
- Integrations: none

## Architecture Layer
- Latency target: `ccl --help` finishes in under 0.5 seconds in a silent pseudo terminal
- Availability target: deferred - recorded in scope
- Scalability target: deferred - recorded in scope
- Security: No new auth. The step adds three modules from `charm.land`. `govulncheck` runs in CI. Data classification: none.
- Data privacy: no regulated data
- Observability: standard defaults
- Cost boundary: none

## Engineering Layer
- Stack: Go 1.27 / none / none / none / none / none / none / GitHub Actions / local build
- Components:
  - `tui` (existing): the model, keys, views, and characters on Bubble Tea v2.
  - `cli` (existing): `tui.go` and `tui_backend.go` keep their calls. The step changes them only if the fallback runs.
  - `install` (existing): changes only if the fallback runs.
- Data ownership: The step owns no data.
- Deployment: the same `ccl` binary. A second binary `ccl-tui` exists only if the fallback runs.
- API versioning: not applicable

### Decisions

- Replace `github.com/charmbracelet/bubbletea`, `lipgloss`, and `bubbles` with `charm.land/bubbletea/v2`, `charm.land/lipgloss/v2`, and `charm.land/bubbles/v2`. The `tui` package is the only importer.
- The step first checks whether the `ccl` binary still queries the terminal at start-up. A Python `pty` run times `ccl --help` and `ccl project list` against the new build. The chart baseline is 5.02 seconds.
- If the run finishes in under 0.5 seconds, the single binary stays. If not, the fallback applies: a second binary `ccl-tui` holds the TUI import, `ccl tui` starts it, and `ccl install` places and signs it beside `ccl`.
- The port follows the v2 API. `View` returns `tea.View`. Key messages use `tea.KeyPressMsg`. The alt screen and mouse settings move onto the view.
- The model tests keep every assertion. Only the API calls change.
- The step captures each TUI state at 100 by 30 cells before and after the port. `freeze` renders each capture to PNG. The images go to `screenshots/` in the run archive and into the PR body.
- The step records the timing in `docs/quirks.md` of the `tui` component and removes the start-up quirk if v2 fixes it.

## Component Paths
- src/tui/
- src/cli/
- src/install/
- docs/
- go.mod
- go.sum
- THIRD_PARTY_LICENSES.md
- scripts/
- ./product.yml
- plan/current/
- plan/backlog/
- plan/changelog/
- ravintio-zero/

## Scope
- In: the v2 port of `tui`, the module swap, the timing run, the before and after images, and the docs
- Out: Piyo, the update key, the waiting state, and any layout or key change
- Deferred: none

## Assumptions
- The `charm.land` modules resolve through the Go module proxy - impact if wrong: the step stops with a `Blocked:` line.
- v2 does not query the terminal in package `init` - impact if wrong: the fallback applies.

## Risks
- R-001: v2 changes the layout. Likelihood medium, impact low. Mitigation: the before and after images compare each state.
- R-002: The v2 API breaks a model test. Likelihood medium, impact low. Mitigation: port the test and keep each assertion.
- R-003: The fallback binary needs signing. Likelihood low, impact medium. Mitigation: `ccl install` places and signs it, and a test covers the path.

## Dependencies
- Upstream: none
- Downstream: step 3 builds Piyo on the v2 model
- Approved dependencies: `charm.land/bubbletea/v2`, `charm.land/lipgloss/v2`, `charm.land/bubbles/v2`, and the dev tool `freeze` (not linked)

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
Human confirmed this design before proceeding: yes (draft-accepted (initiative)) // Date and Time confirmed: 29 Nov 2026 @ 04:27 PM GMT
