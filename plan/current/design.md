# Design - 0000053-remove-hub

## Feature
- Problem: The hub opens an empty window, reopens it within 60 seconds, and gives phone control that the human doesn't want.
- Adoption mode: standard-iterative (signal: source in `src/` beside archives in `plan/_archive/`)
- Feature ID: 0000053-remove-hub
- Discovery: see `plan/current/discovery.md` (raw discovery findings. Do not embed them here. This document records confirmed decisions only)

## Product Layer
- User stories:
  - US-001: As a launcher user, I no longer see a hub command or hub session, so that no empty window opens.
  - US-002: As a launcher user, I run `ccl install` or `ccl uninstall` and the old supervisor job and hub files go, so that nothing reopens a hub.
  - US-003: As a launcher user, I see sessions with no hub column, and `close --all`, `snapshot`, and `update` treat every session alike, so that no session gets special handling.
  - US-004: As a launcher user, I run `ccl doctor` and it checks nothing about the hub, so that it reports no failure for a removed part.
- Acceptance criteria confirmed: 4
- Constraints: Nobody else uses `ccl`, so the step adds no alias. The changelog carries a `Breaking:` line. Each destructive schema change waits for human approval.
- Integrations: none

## Architecture Layer
- Latency target: deferred - recorded in scope
- Availability target: deferred - recorded in scope
- Scalability target: deferred - recorded in scope
- Security: The change removes a Remote Control entry point and the hub allowlist. The cleanup deletes only named paths inside the data folder and one plist in `~/Library/LaunchAgents`. Data classification: local session names and folder paths.
- Data privacy: no regulated data
- Observability: standard defaults
- Cost boundary: not constrained

## Engineering Layer
- Stack: Go 1.27 / none / none / none / none / none / none / GitHub Actions / local build
- Components:
  - `hub` (removed): the component, its manifest, docs, and data contract go.
  - `install` (existing): gains a legacy cleanup that boots out the job, deletes the plist, and deletes the hub folder, `hub-health.json`, and the supervisor log. It loses the agent and the hub Bash probe.
  - `registry` (existing): drops `Entry.Hub`.
  - `lifecycle` (existing): drops `Job.IncludeHub` and `Session.Hub`. The reopen runs one pass.
  - `sessions` (existing): `CloseAll` skips only an exited entry.
  - `cli` (existing): drops `ccl hub`, the HUB column and field of `ccl list`, and the hub checks of `ccl doctor`.
- Data ownership: `hub-health.json` loses its owner and the install deletes it. `registry` owns `sessions.json`. `lifecycle` owns `job.json`.
- Deployment: the same `ccl` binary.
- API versioning: not applicable

### Decisions

- The install runs the legacy cleanup on every `Install` and `Uninstall`. It runs `launchctl bootout gui/{uid}/com.ccl.hub-supervisor`, ignores a failure because the job may not exist, and deletes `~/Library/LaunchAgents/com.ccl.hub-supervisor.plist`. It then deletes `{data}/hub`, `{data}/hub-health.json`, and `{data}/logs/hub-supervisor.log`. A missing path is no error. Any other error fails the command.
- `ccl uninstall --keep-data` still deletes the plist and boots out the job, and keeps the data folder as it is.
- `ccl list --json` drops the `hub` key. `ccl list` drops the HUB column.
- A `sessions.json` or `job.json` that holds `"hub"` still loads, because the decoder ignores unknown fields. The next write drops the field.
- The `ccl update` snapshot now includes every running session. An old hub window that stays open snapshots and reopens as an ordinary session. The install doesn't close that window.
- ADR-0000013, ADR-0000015, and ADR-0000022 get status `superseded`. A new ADR records the removal.
- Three destructive schema changes need approval: the `hub` component and its `hub-health.json` contract, the `hub` field of `sessions.json`, and the `hub` field of `job.json`. The step writes a proposal for each and stops.

## Component Paths
- src/hub/
- src/install/
- src/registry/
- src/lifecycle/
- src/sessions/
- src/cli/
- src/resume/
- src/tui/
- docs/
- ./product.yml
- ./README.md
- plan/current/
- plan/backlog/
- plan/changelog/
- ravintio-zero/

## Scope
- In: the removal above, the legacy cleanup, the doc and ADR updates
- Out: animated characters (step 7), a phone-control replacement
- Deferred: none

## Assumptions
- An old `sessions.json` that holds `"hub": true` loads without error - impact if wrong: `ccl list` fails on an old install.
- `launchctl bootout` of an absent job fails with a non-zero exit - impact if wrong: the cleanup reports an error on a clean Mac. The cleanup ignores that failure.

## Risks
- R-001: The cleanup deletes the wrong folder. Likelihood low, impact high. Mitigation: it joins fixed names to the data folder, and a test checks the paths.
- R-002: An old hub window stays open and joins the snapshot. Likelihood medium, impact low. Mitigation: the quirks file says so.
- R-003: Coverage falls below the 80% gate after deleting tests with the code. Likelihood low, impact medium. Mitigation: test the cleanup with a fake runner.

## Dependencies
- Upstream: `registry`, `lifecycle`, `sessions`
- Downstream: step 7 (animated characters) touches `tui` only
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
Human confirmed this design before proceeding: yes (draft-accepted (initiative)) // Date and Time confirmed: 28 Nov 2026 @ 01:24 PM GMT
