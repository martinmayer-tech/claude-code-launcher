# Design - 0000077-project-add-config-only

## Feature
- Problem: `ccl project add` opens a Terminal window for each project it saves, so a batch of adds opens a batch of windows.
- Adoption mode: standard-iterative (signal: source in `src/` beside archives in `plan/_archive/`)
- Feature ID: 0000077-project-add-config-only
- Discovery: see `plan/current/discovery.md` (raw discovery findings. Do not embed them here. This document records confirmed decisions only)

## Product Layer
- User stories:
  - US-001: As a launcher user, I run `ccl project add {path}`, so that the project lands on disk and no window opens.
  - US-002: As a launcher user, I read the next command in the success line, so that I know how to start a session.
- Acceptance criteria confirmed: 5
- Constraints: The success line reads `Added project {name} ({path}). Run 'ccl open {name}' to start a session.` The exit code is 0.
- Integrations: none

## Architecture Layer
- Latency target: deferred - recorded in scope
- Availability target: deferred - recorded in scope
- Scalability target: deferred - recorded in scope
- Security: No new auth. The trust check stays before the save. Data classification: none.
- Data privacy: no regulated data
- Observability: standard defaults
- Cost boundary: not constrained

## Engineering Layer
- Stack: Go 1.27 / none / none / none / none / none / none / GitHub Actions / local build
- Components:
  - `cli` (existing): `runProjectAdd` checks trust, saves the project, and prints the new line. It drops `newOpener`, `Open`, and `openFailed` from this command. The `project` summary and the help pages drop the window.
  - `projects` (existing): the interface contract states that add opens no window.
- Data ownership: `projects` owns the project folders. The step owns no new data.
- Deployment: the same `ccl` binary.
- API versioning: not applicable

### Decisions

- The JSON output keeps `name` and `path` and drops `sessionId` and `windowId`. The chart accepts the break and the changelog records it.
- The test uses the existing `fakeOpener` style in `src/cli` and asserts zero `Open` calls. It fails first because the old code calls `Open`.
- Text lines change in `src/cli/project.go`, `src/cli/help.go`, `src/cli/docs/`, `src/cli/component.yml`, `src/projects/docs/interface-contract.md`, and `docs/user-guide.md`.
- `Breaking:` goes into the changelog entry at ship.

## Component Paths
- src/cli/
- src/projects/
- docs/
- plan/current/
- plan/backlog/
- plan/changelog/
- plan/_archive/
- ravintio-zero/

## Scope
- In: `runProjectAdd`, the help text, the contract, the component docs, the user guide, the new test, and the changelog line
- Out: a restore flag or alias, changes to `ccl open`, and the TUI
- Deferred: none

## Assumptions
- No script reads `sessionId` or `windowId` from the `project add` JSON - impact if wrong: that script breaks. The chart accepts the break.

## Risks
- R-001: A doc or test still names the old behaviour. Likelihood medium, impact low. Mitigation: grep for `opens a`, `first session`, and `windowId` before ship.
- R-002: An existing test asserts the old success line. Likelihood high, impact low. Mitigation: update the test with the change.

## Dependencies
- Upstream: none
- Downstream: step 2 adds a project add path to the TUI and relies on add opening no window.
- Approved dependencies: none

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
Human confirmed this design before proceeding: yes (draft-accepted (initiative)) // Date and Time confirmed: 30 Nov 2026 @ 07:33 AM GMT
