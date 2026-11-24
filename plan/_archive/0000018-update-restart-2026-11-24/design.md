# Design - 0000018-update-restart

## Feature
- Problem: An upgrade of Claude Code needs every session closed, and the hub session runs the upgrade command. A command that closes its own window stops half way, and `ccl snapshot` skips the hub on purpose.
- Adoption mode: standard-iterative (signal: `plan/_archive/` holds eight runs and `src/` holds their source)
- Feature ID: 0000018-update-restart
- Discovery: see `plan/current/discovery.md` (raw discovery findings. Do not embed them here. This document records confirmed decisions only)

## Product Layer
- User stories:
  - US-001: As an operator, I need a status file with both versions and the outcome, so that I can see what the update did
  - US-002: As an operator, I need a job that closes all sessions, upgrades, and reopens them. It reopens them even if the upgrade fails.
  - US-003: As an operator, I need the job to close the hub and to reopen it last, so that the caller returns after its peers
  - US-004: As an operator, I need `ccl update` and `ccl restart` to return a job id at once. The caller then exits before the job closes its window.
- Acceptance criteria confirmed: 7
- Constraints: Standard library only. Every command supports `--json`. Minor bump from 0.9.0.
- Integrations: Homebrew (`brew`), `claude --version`, and `launchctl`, each through a process call that tests replace with a fake.

## Architecture Layer
- Latency target: deferred - recorded in scope
- Availability target: deferred - recorded in scope
- Scalability target: deferred - recorded in scope
- Security: no authentication and no authorisation. The CLI runs as the local user. The plist, the status file, and the logs have mode `0600` in folders of mode `0700`. The job runs fixed argument arrays and no shell. The job id is 16 lowercase hex digits, and every path and label derives from it. The status file holds no token and no Remote Control URL.
- Data privacy: no regulated data. The status file holds two version strings, an outcome, and times. Process output reaches the log file only after the job cuts it to its first 4 KiB and drops every line that holds `http`.
- Observability: the job log at `logs/{id}.log` records each step. The status file carries the result.
- Cost boundary: not constrained

## Engineering Layer
- Stack: backend Go (standard library only). CI GitHub Actions on macOS. Build target local. No frontend, database, ORM, IaC, cloud, or compute.
- Components:
  - `lifecycle` - gains `update.go` (the update steps), `status.go` (the status file), and `brew.go` (cask lookup and the process runner). It also gains `launchd.go` (plist and launcher) and a hub-last reopen in `job.go`.
  - `cli` - gains `src/cli/update.go` for `ccl update`, `ccl restart`, and the hidden `job-run`
- Data ownership: `lifecycle` owns `job.json`, `job.lock`, `update.json`, `jobs/`, and `logs/`. `registry` owns `sessions.json`. `lifecycle` reads entries through the registry API and writes none.
- Decisions:
  - D-1: `Job` gains `IncludeHub`. When set, `Snapshot` records the hub entry like any other running entry. A `Session` gains `Hub bool` with `omitempty`. Old job files read as before. The reopen runs every non-hub session first, then every hub session. This order holds for `ccl restore` too.
  - D-2: `Updater.Run` calls `Job.Snapshot` with `IncludeHub`, then the upgrade, then `Job.Restore`. A failed snapshot close never stops the job. The restore always runs. `restart` skips the upgrade.
  - D-3: The cask lookup runs `brew list --cask` and picks `claude-code@latest`, then `claude-code`. With neither, the outcome reads `not-installed` and the job skips the upgrade.
  - D-4: The upgrade runs `brew upgrade --cask {cask}` with `HOMEBREW_NO_AUTO_UPDATE=1` in its own process group and a 10-minute timeout. On a timeout the runner sends `SIGKILL` to the group. The outcome reads `timeout`. A non-zero exit reads `failed`. A zero exit reads `upgraded` when the version changed and `unchanged` when it did not.
  - D-5: `claude --version` runs before and after the upgrade. A failed call records an empty string and does not stop the job. A restart records the version once, as both values.
  - D-6: `update.json` holds `schemaVersion`, `id`, `kind` (`update` or `restart`), `state` (`running` or `done`), `outcome`, `cask`, `versionBefore`, `versionAfter`, `startedAt`, `finishedAt`, and `detail`. Every write goes through a temp file and a rename. The first write reads `running` with an empty outcome.
  - D-7: `Launcher.Start` makes a 16 hex digit id with `crypto/rand`, creates `logs/` and `jobs/`, writes `jobs/{id}.plist`, and runs `launchctl bootstrap gui/{uid} {plist}`. The plist holds the label `com.ccl.job.{id}` and `RunAtLoad`. `ProgramArguments` holds the absolute `ccl` path, `job-run`, the kind, and the id. `EnvironmentVariables` sets `PATH` and `HOME`. The plist also names the stdout and stderr log paths. The start refuses with `ErrJobOpen` while `job.json` holds an open job.
  - D-8: `job-run` is a hidden command. `cli.Command` gains `Hidden`, and the help skips a hidden command. After the job writes its final status, it runs `launchctl bootout gui/{uid}/com.ccl.job.{id}` and ignores a failure.
  - D-9: The job ends with exit code 0 when it reached `done` and 1 when the restore left a session open. The status file `state` reads `done` in both cases and the `detail` names the open count.
- Deployment: a local binary built with `go build`. No packaging in this step.
- API versioning: not applicable

## Component Paths
- src/lifecycle/
- src/cli/
- docs/
- plan/
- ./product.yml

## Scope
- In: `ccl update`, `ccl restart`, the hidden `job-run`, the launchd plist and launcher, and the cask lookup and upgrade. Also the status file and the hub-last reopen with its `Hub` field.
- Out: the hub session and supervisor (steps 10 and 11), a command that reads the status file, and a retry of a failed upgrade. Also any change to `close` or `resume`.
- Deferred: none

## Assumptions
- `launchctl bootstrap gui/{uid}` works from a Terminal session - impact if wrong: `ccl update` prints the `launchctl` error and exits 1 with no job started.
- A reused pid keeps a stale lock - impact if wrong: the job refuses until the pid ends. The error names the pid.
- `claude --version` prints the version first - impact if wrong: the status file holds a wrong string. The outcome stays right.

## Risks
- The job closes the hub window before the status file reads `done` - likelihood medium, impact low. The status file sits on disk and the job runs on without a window.
- The timeout leaves a brew child running - likelihood low, impact medium. The runner stops the whole process group.
- A reopen of the hub fails - likelihood low, impact high. The job keeps the hub `reopen-failed`, and `ccl restore` retries it.

## Dependencies
- Upstream: steps 3, 6, 7, and 8 (`registry`, `sessions`, `resume`, `lifecycle`)
- Downstream: step 11 (the hub supervisor) calls the update and restart commands.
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
Human confirmed this design before proceeding: draft-accepted (initiative) // Date and Time confirmed: 24 Nov 2026 @ 02:50 a.m. UTC
