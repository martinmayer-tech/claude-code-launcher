# Design - 0000052-session-tui

## Feature
- Problem: The hub confuses the human, and local session control has no clear interface.
- Adoption mode: standard-iterative (signal: source in `src/` beside archives in `plan/_archive/`)
- Feature ID: 0000052-session-tui
- Discovery: see `plan/current/discovery.md` (raw discovery findings. Do not embed them here. This document records confirmed decisions only)

## Product Layer
- User stories:
  - US-001: As a launcher user, I see my projects and open sessions with their status, so that I know what runs.
  - US-002: As a launcher user, I open or resume a session for a project, so that I start work without typing a command.
  - US-003: As a launcher user, I close a session, so that I stop work from the same screen.
  - US-004: As a launcher user, I snapshot and restore sessions from the screen, so that I survive a restart.
  - US-005: As a launcher user, I see each project's Remote Control setting, so that I know how a session starts.
  - US-006: As a launcher user, I run `ccl` or `ccl tui` to open the screen, so that I need no new habit.
  - US-007: As a maintainer, I read each linked module and its licence in one file, so that I meet the licence notice terms.
- Acceptance criteria confirmed: 4
- Constraints: The TUI owns no data and writes no file. `ccl --help` still prints help. The `--json` flag keeps its meaning.
- Integrations: none

## Architecture Layer
- Latency target: deferred - recorded in scope
- Availability target: deferred - recorded in scope
- Scalability target: deferred - recorded in scope
- Security: No new auth. The backend uses the same packages as the commands, so the trust check and the closed-session rules stay in force. Data classification: local session names and folder paths.
- Data privacy: no regulated data
- Observability: standard defaults
- Cost boundary: not constrained

## Engineering Layer
- Stack: Go 1.27 / none / none / none / none / none / none / GitHub Actions / local build
- Components:
  - `tui` (new): the Bubble Tea model, its keys, and its views. It talks to a `Backend` interface and owns no data.
  - `cli` (existing): registers `ccl tui`, starts the TUI for no arguments on a terminal, and wires the real `Backend` to the existing packages.
- Data ownership: no new data. `projects` owns project config, `registry` owns `sessions.json`, and `lifecycle` owns snapshot state.
- Deployment: the same `ccl` binary.
- API versioning: not applicable

### Decisions

- The `tui` package never imports `cli`. It defines `Backend`, `Project`, `Session`, and `PastSession`. The `cli` adapter maps the real packages to them.
- `Run(args)` in `cli` starts the TUI when no argument remains and standard output is a terminal. With `--json`, or when the output isn't a terminal, it prints help as today.
- A tick every 2 seconds loads the session list through a command. A failed load shows in the status line.
- Keys: up and down move, tab switches the list, `o` opens, `r` lists past sessions to resume, `c` closes, `s` snapshots, `R` restores, `q` quits.
- A close asks for a second press of `c` to confirm.
- The build links `bubbletea`, `lipgloss`, and `bubbles` (`key` and `help`). A new ADR supersedes ADR-0000001 for them.
- `THIRD_PARTY_LICENSES.md` at the repo root lists each linked module and its licence.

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
- In: the `tui` component, `ccl tui`, no-argument start on a terminal, the 2-second refresh, the licence file, and the docs
- Out: animated characters (step 7), Remote Control changes from the TUI, hub removal (step 5)
- Deferred: hub handling in the TUI waits for step 5, which removes the hub

## Assumptions
- Standard output is a terminal when the human runs `ccl` alone - impact if wrong: the program prints help instead of the TUI.
- `go get` reaches the module proxy in CI - impact if wrong: the build fails and the step stops.

## Risks
- R-001: A new dependency tree widens the supply chain surface. Likelihood medium, impact medium. Mitigation: pin exact versions, run `govulncheck`, and list each module in the licence file.
- R-002: The 2-second refresh runs `osascript` each time. Likelihood medium, impact low. Mitigation: the chart accepted this cost.
- R-003: Coverage can fall below the 80% gate. Likelihood medium, impact medium. Mitigation: test the model with fakes.

## Dependencies
- Upstream: `projects`, `registry`, `sessions`, `resume`, `lifecycle`
- Downstream: step 7 (animated characters) extends the `tui` views
- Approved dependencies: `github.com/charmbracelet/bubbletea` v1.3.10 (library, TUI model, update loop, and key events, MIT). `github.com/charmbracelet/lipgloss` v1.1.0 (library, colour, borders, and layout, MIT). `github.com/charmbracelet/bubbles` v1.0.0 (library, list, table, and help widgets, MIT).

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
Human confirmed this design before proceeding: yes (draft-accepted (initiative)) // Date and Time confirmed: 28 Nov 2026 @ 01:05 PM GMT
