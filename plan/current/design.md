# Design - 0000022-hub-supervisor

## Feature
- Problem: If the hub window closes or crashes, the phone loses its only way in. Nothing reopens it.
- Adoption mode: standard-iterative (signal: `plan/_archive/` holds ten runs and `src/` holds their source)
- Feature ID: 0000022-hub-supervisor
- Discovery: see `plan/current/discovery.md` (raw discovery findings. Do not embed them here. This document records confirmed decisions only)

## Product Layer
- User stories:
  - US-001: As a phone user, I want a missing hub to reopen, so that the phone keeps its way in
  - US-002: As an operator, I want a limit of three starts in ten minutes, so that a broken hub opens no endless windows
  - US-003: As an operator, I want the supervisor to skip while an update job runs, so that it never races the update
  - US-004: As a phone user, I want a launch agent to run the check, so that no one runs it by hand
- Acceptance criteria confirmed: 6
- Constraints: Standard library only. Every command supports `--json`. Minor bump from 0.10.0.
- Integrations: `launchctl` through the `lifecycle.Runner` interface

## Architecture Layer
- Latency target: deferred - recorded in scope
- Availability target: the hub reopens within about 60 seconds of a failure
- Scalability target: deferred - recorded in scope
- Security: no authentication and no authorisation. The CLI runs as the local user. The plist and `hub-health.json` have mode `0600`. The data folder has mode `0700`. The plist holds no token and no URL.
- Data privacy: no regulated data
- Observability: the agent writes stdout and stderr to `{ccl dir}/logs/hub-supervisor.log`. `hub-health.json` holds the state and the recent start times.
- Cost boundary: not constrained

## Engineering Layer
- Stack: backend Go (standard library only). CI GitHub Actions on macOS. Build target local. No frontend, database, ORM, IaC, cloud, or compute.
- Components:
  - `hub` - gains `Supervisor` and `Agent`, and splits `Starter.Running` out of `Start`
  - `lifecycle` - exports `TakeLock` and `JobOpen`
  - `cli` - gains `ccl hub ensure` and `ccl hub agent install|remove` in `src/cli/hub.go`
- Data ownership: `registry` owns `sessions.json`. `lifecycle` owns `job.json`, `job.lock`, and `update.json`. `hub` owns `hub-health.json` and the plist.
- Decisions:
  - D-1: `ccl hub ensure` runs one check and exits. The launch agent repeats it with `RunAtLoad` and `StartInterval` of 60 seconds.
  - D-2: `Starter.Running` reads the registry, finds the hub entry, and tests its tty for a `claude` process. `Start` calls the same code, so the two never disagree.
  - D-3: A hub counts as gone when no entry carries the hub flag, the entry has no tty, or the tty runs no `claude`.
  - D-4: `Ensure` takes `job.lock` through `lifecycle.TakeLock`, and releases it on return. If a live process holds the lock, `Ensure` opens nothing and reports `skipped: update job running`. If `job.json` shows a phase other than `done`, `Ensure` opens nothing and reports `skipped: a job is open`. Both exit 0.
  - D-5: The state file is `{ccl dir}/hub-health.json` with schema version 1. It holds `state` (`ok` or `unhealthy`), `detail`, `updatedAt`, and `starts`, a list of RFC 3339 UTC times. The step records a start before it calls `Start`, so a failed start counts.
  - D-6: Before each start, `Ensure` drops starts older than 10 minutes. If 3 remain, it writes `state: unhealthy` with `detail: hub unhealthy`, opens nothing, and returns `ErrUnhealthy`. The command exits 1.
  - D-7: A running hub writes `state: ok` and keeps the recorded starts. A flapping hub keeps its count.
  - D-8: The file is a new additive schema file that the chart did not predict. The chart's fallback reads `pre-approved`, so the proposal at `src/hub/docs/migrations/proposed-hub-health-file.md` carries the status `approved (initiative chart fallback)`.
  - D-9: The step writes `hub unhealthy` to `hub-health.json` and not to `update-status.json`. `hub` must not write the update status, and no component writes `update-status.json` today.
  - D-10: `Agent.Install` writes `{home}/Library/LaunchAgents/com.ccl.hub-supervisor.plist`, then runs `launchctl bootout` for a loaded copy and `launchctl bootstrap gui/{uid}`. `Remove` runs `bootout` and deletes the plist. Each ignores a `bootout` failure.
  - D-11: The plist runs `{exe} hub ensure`, sets `HOME` and `PATH`, and sends output to `{ccl dir}/logs/hub-supervisor.log`.
  - D-12: The step does not call `Agent.Install` from `ccl install`. Step 12 owns install.
  - D-13: `ccl` manages no sleep. The human's own `caffeinate` keeps the Mac awake.
- Deployment: a local binary built with `go build`. The agent runs that binary.
- API versioning: not applicable

## Component Paths
- src/hub/
- src/lifecycle/
- src/cli/
- docs/
- plan/
- ./product.yml

## Scope
- In: `ccl hub ensure`, the check, the backoff, the lock, `hub-health.json`, the launch agent install and remove, and the docs.
- Out: sleep management, the call from `ccl install`, any change to the hub folder or allowlist, and a real-window run
- Deferred: none

## Assumptions
- A launchd user agent can open a Terminal window through the Terminal adapter - impact if wrong: the supervisor starts fail and the backoff writes `hub unhealthy`. The human-verified check finds it.
- `StartInterval` of 60 runs the job each minute during a login session - impact if wrong: the hub stays down until the next login.
- The `ccl` binary stays at the path the plist names - impact if wrong: the agent fails each run. Step 12 reinstalls it.

## Risks
- The supervisor and an update job race - likelihood low, impact medium. Both take `job.lock`, and `Ensure` skips an open job.
- The supervisor reopens a hub the human closed on purpose - likelihood medium, impact low. The human runs `ccl hub agent remove` to stop it.
- A broken hub opens three windows before the backoff stops it - likelihood low, impact low. The limit is 3 starts in 10 minutes.
- `hub-health.json` is corrupt - likelihood low, impact low. `Ensure` treats an unreadable file as an empty history and rewrites it.

## Dependencies
- Upstream: steps 9 and 10 (`lifecycle` and `hub`).
- Downstream: step 12 installs the agent and reports its state.
- Approved dependencies: none. From `initiative.md`.

## Active Skills
None

## Skill Map
| Requirement | Best-fit Skill | Rationale |
|-------------|----------------|-----------|
| All requirements | ravintio-implement | Each requirement is Go code with tests and docs. |

## Repo Instructions
- `agent-permissions.md`: standing grants to commit, push, and raise PRs on any branch except `main`. The agent never merges into `main`.
- `grep-tests-before-moving-files.md`: grep every test folder for a file's old path before a move.

## Confirmation
Human confirmed this design before proceeding: draft-accepted (initiative) // Date and Time confirmed: 24 Nov 2026 @ 3:28 AM UTC
