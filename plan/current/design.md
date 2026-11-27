# Design - 0000054-launcher-cleanup

## Feature
- Problem: `ccl` never removes the launcher script of an ended session, and `ccl doctor` prints `{` as the `claude-auth` detail.
- Adoption mode: standard-iterative (signal: `docs/about.md` beside `plan/_archive/`)
- Feature ID: 0000054-launcher-cleanup
- Track: light
- Version: last known 0.12.4, bump patch, planned 0.12.5. The merge queue sets the released version.
- Discovery: see `plan/current/discovery.md` (raw discovery findings. Do not embed them here. This document records confirmed decisions only)

## Product Layer
- User stories:
  - US-001: As a ccl user, I run `ccl list` or `ccl close`, so that the launcher scripts of ended sessions disappear and the folder holds only live ones.
  - US-002: As a ccl user, I run `ccl doctor`, so that the `claude-auth` line reads `logged in with claude.ai`.
- Acceptance criteria confirmed: 3
  - With the fake adapter, a launcher whose session has ended is gone after the next `ccl list`, and a running session's launcher stays.
  - With a fake `claude` that prints the real JSON, the `claude-auth` detail reads `logged in with claude.ai`.
  - If the JSON lacks the expected field, the detail prints the raw first line and the check passes.
- Constraints: no schema change. No new dependency.
- Integrations: none

## Architecture Layer
- Latency target: deferred - recorded in scope
- Availability target: deferred - recorded in scope
- Scalability target: deferred - recorded in scope
- Security: no auth change. The prune removes only files named `launcher-{uuid}.sh` with a valid uuid inside the launcher folder. It follows no symlink. Data classification: local files, no personal data. The doctor detail prints no email or organisation.
- Data privacy: no regulated data
- Observability: standard defaults
- Cost boundary: not constrained

## Engineering Layer
- Stack: Go, go test, GitHub Actions, build target local
- Components:
  - terminal: gains `PruneLaunchers` and `LauncherUUID`.
  - sessions: gains `PruneLaunchers`, which picks the uuids to keep from the live windows and the reconciled entries.
  - cli: calls the prune after `ccl list` and `ccl close`, and parses the auth JSON in `ccl doctor`.
- Data ownership: terminal owns the `launchers/` folder. registry owns `sessions.json`. This step writes neither schema.
- Deployment: single binary, unchanged
- API versioning: not applicable

## Component Paths
- src/terminal/
- src/sessions/
- src/cli/
- plan/
- docs/

## Scope
- In: remove stale launchers from `ccl list` and `ccl close`. Keep a running session's launcher. Print `logged in with {authMethod}` from the auth JSON.
- Out: a registry field for the launcher path. Any change to `ccl open` and `ccl resume`.
- Deferred: a timer-driven cleanup. It blocks nothing.

## Assumptions
- The window title `ccl:{name}:{uuid}` carries the launcher uuid (ADR 0000019) - impact if wrong: the prune keeps or removes the wrong launcher.
- `claude auth status` prints JSON with `loggedIn` and `authMethod` - impact if wrong: the detail falls back to the raw first line, as the chart decision says.
- A launcher younger than one minute may belong to a window that is still registering - impact if wrong: a launcher survives one extra list.

## Risks
- A prune removes a launcher that Terminal has not yet started. Likelihood low, impact medium. Mitigation: skip files younger than one minute, and remove nothing when the window list fails.
- A failed removal breaks `ccl list`. Likelihood low, impact low. Mitigation: the prune never fails the command.

## Dependencies
- Upstream: none
- Downstream: none
- Approved dependencies: none (initiative.md rows for step 6)

## Active Skills
None

## Skill Map
| Requirement | Best-fit Skill | Rationale |
|-------------|----------------|-----------|
| REQ-001 - launcher prune | ravintio-implement | Go code with tests |
| REQ-002 - auth detail | ravintio-implement | Go code with tests |

## Repo Instructions
- agent-permissions.md and grep-tests-before-moving-files.md in `ravintio-overrides/instructions/`. This step moves no file.

## Confirmation
Human confirmed this design before proceeding: yes (draft-accepted (initiative)) // Date and Time confirmed: 27 Nov 2026 @ 02:11 AM local
