# Design - 0000066-tui-piyo-and-waiting

## Feature
- Problem: The TUI has no update key, and a session that waits for input looks like an exited one.
- Adoption mode: standard-iterative (signal: source in `src/` beside archives in `plan/_archive/`)
- Feature ID: 0000066-tui-piyo-and-waiting
- Discovery: see `plan/current/discovery.md` (raw discovery findings. Do not embed them here. This document records confirmed decisions only)

## Product Layer
- User stories:
  - US-001: As a launcher user, I press `u` in the TUI and confirm, so that Claude Code upgrades and every session reopens. I stay on the screen.
  - US-002: As a launcher user, I see sleepy Mochi on a session that waits for my input, so that I know which window needs me.
- Acceptance criteria confirmed: 5
- Constraints: The registry never writes the Claude Code files. The update key asks first.
- Integrations: `~/.claude/sessions/{pid}.json`, read only

## Architecture Layer
- Latency target: deferred - recorded in scope
- Availability target: deferred - recorded in scope
- Scalability target: deferred - recorded in scope
- Security: No new auth. The session files hold peer connection data, so the reader decodes only `sessionId` and `status` and never stores or logs the rest. Data classification: none.
- Data privacy: no regulated data
- Observability: standard defaults
- Cost boundary: not constrained

## Engineering Layer
- Stack: Go 1.27 / none / none / none / none / none / none / GitHub Actions / local build
- Components:
  - `tui` (existing): key `u`, confirmation, Piyo, `Backend.Update`, `Backend.UpdateStatus`, faces for `waiting` and `exited`.
  - `cli` (existing): `tuiBackend.Update` starts the update job. `tuiBackend.UpdateStatus` reads `update.json`.
  - `registry` (existing): status `waiting`, `Status.Live()`, and a session-state reader that `Reconcile` consults.
  - `lifecycle` (existing): snapshot keeps every live session.
- Data ownership: `registry` owns `sessions.json`. `lifecycle` owns `update.json`. The step owns no new data.
- Deployment: the same `ccl` binary.
- API versioning: not applicable

### Decisions

- Claude Code reports a waiting state, so the chart row "Claude Code reports no waiting state" does not apply. The finding is in `discovery.md`.
- Add `StatusWaiting = "waiting"` to the registry and a method `Live()` that is true for `running` and `waiting`. Snapshot uses `Live()`.
- `Reconcile` reads `~/.claude/sessions/*.json` through an injected `SessionStateReader`. A `running` verdict becomes `waiting` when the file whose `sessionId` equals the entry's reports `status: "waiting"`. Any read error leaves `running`. `Open` sets a default reader.
- `registry` writes no Claude Code file. The reader decodes only `sessionId` and `status`.
- The additive schema change matches the chart row for step 3. The proposal is `src/registry/docs/migrations/proposed-waiting-status.md`, status `approved (initiative chart)`.
- The TUI maps `waiting` to sleepy Mochi and `exited` to a new static face `(-_-)` in the faded colour. `unknown` and `window-lost` keep the dizzy face.
- Key `u` follows the close pattern. The first press shows `update Claude Code? every session closes and reopens. press u again to confirm, any other key cancels`. The second press calls `Backend.Update`.
- `Backend.Update() (string, error)` starts the job and returns at once. `Backend.UpdateStatus() (UpdateState, error)` reports `Done` and a one-line `Text`. The model polls it on each refresh tick while its own update runs.
- Piyo plays `( ◯ )` while the job runs and `( •ө• )` for four animation ticks after it ends. The model holds `updating` and `hatch` fields. With motion off, Piyo stays on the first frame. Piyo leads the status line, as Hamu does.
- Each Piyo frame has one column width through `padFrames`. A test measures it with `go-runewidth`.
- `freeze` renders the new TUI states at 100 by 30 cells to PNG in `screenshots/` of the run archive.

## Component Paths
- src/tui/
- src/cli/
- src/registry/
- src/lifecycle/
- docs/
- scripts/
- ./product.yml
- plan/current/
- plan/backlog/
- plan/changelog/
- ravintio-zero/

## Scope
- In: the update key, Piyo, the waiting status, the faces, the snapshot fix, and the docs
- Out: Claude Code hooks, a `waitingFor` display, and any other key
- Deferred: none

## Assumptions
- The session file `sessionId` equals the id that `ccl` passes with `--session-id` - impact if wrong: the status stays `running`.
- Claude Code writes `status: "waiting"` while it waits for input - impact if wrong: the status stays `running`.

## Risks
- R-001: The session file format changes in a later Claude Code release. Likelihood medium, impact low. Mitigation: any read or decode failure leaves `running`.
- R-002: A kaomoji glyph measures differently in Terminal. Likelihood low, impact low. Mitigation: the width test and the images.
- R-003: A waiting session drops from a snapshot. Likelihood high without the fix, impact high. Mitigation: `Live()` and a test.

## Dependencies
- Upstream: step 2, the v2 model
- Downstream: none
- Approved dependencies: none new in `go.mod`. The dev tool `freeze` stays out of the binary.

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
Human confirmed this design before proceeding: yes (draft-accepted (initiative)) // Date and Time confirmed: 29 Nov 2026 @ 07:40 PM GMT
