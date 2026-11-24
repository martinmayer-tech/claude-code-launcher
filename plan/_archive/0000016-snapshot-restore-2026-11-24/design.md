# Design - 0000016-snapshot-restore

## Feature
- Problem: Restart, update, and reboot need one safe way to close every session and reopen it later. Today the user closes each session by hand and resumes each by hand.
- Adoption mode: standard-iterative (signal: `plan/_archive/` holds seven runs and `src/` holds their source)
- Feature ID: 0000016-snapshot-restore
- Discovery: see `plan/current/discovery.md` (raw discovery findings. Do not embed them here. This document records confirmed decisions only)

## Product Layer
- User stories:
  - US-001: As a maintainer, I need a job file and a lock, so that a stopped job finishes and two jobs never run together
  - US-002: As an operator, I run `ccl snapshot`, so that the job records and closes every running session except the hub
  - US-003: As an operator, I run `ccl restore`, so that every recorded session reopens exactly once, and an interrupted job finishes
- Acceptance criteria confirmed: 6
- Constraints: Standard library only. Every command supports `--json`. Minor bump from 0.7.0.
- Integrations: none

## Architecture Layer
- Latency target: deferred - recorded in scope
- Availability target: deferred - recorded in scope
- Scalability target: deferred - recorded in scope
- Security: no authentication and no authorisation. The CLI runs as the local user. The job file and the lock have mode `0600` in a folder of mode `0700`. The job opens only the repo folder and session id that the registry recorded, and it passes them to `resume`, which checks the id pattern.
- Data privacy: no regulated data. The job file holds repo paths and session ids.
- Observability: standard defaults. Errors go to stderr and the exit code carries the result.
- Cost boundary: not constrained

## Engineering Layer
- Stack: backend Go (standard library only). CI GitHub Actions on macOS. Build target local. No frontend, database, ORM, IaC, cloud, or compute.
- Components:
  - `lifecycle` - new. Holds `job.go`, `state.go`, and `lock.go`.
  - `cli` - gains `src/cli/snapshot.go` and `src/cli/restore.go`
- Data ownership: `lifecycle` owns `job.json` and `job.lock`. `registry` owns `sessions.json`. `lifecycle` reads entries through the registry API and writes none.
- Decisions:
  - D-1: Two commands. `ccl snapshot` snapshots and closes. `ccl restore` finishes any open job and reopens. A restore never closes a session that has no record in the job. `Job.Run` chains both for step 9.
  - D-2: `job.json` sits beside `sessions.json`. It holds `schemaVersion`, `phase`, `startedAt`, `updatedAt`, and a `sessions` array. Each session holds `name`, `repoPath`, `sessionId`, `state`, and `detail`.
  - D-3: The phases run in order: `snapshotted`, `closed`, `reopening`, and `done`. The job writes the phase with a temp file, an `fsync`, and a rename before it takes the next action. A session state change writes the file the same way.
  - D-4: The snapshot calls `Reconcile` first and records each entry that reads `running` and has no `Hub` flag. A job file in a phase other than `done` refuses a new snapshot with `ErrJobOpen`. A `done` file gives way to the new job.
  - D-5: Session states are `pending`, `closed`, `close-failed`, `reopened`, `reopen-failed`, and `skipped`. A close failure leaves the session running. The job never reopens it, and a later restore does not retry the close. A reopen failure stays retryable.
  - D-6: A session reopens exactly once. The state `reopened` records it. If the process stops after `Resume` succeeds and before the write, the next run calls `Resume`. `ErrSessionOpen` then means the session already runs, so the job records `reopened`.
  - D-7: A session whose repo folder is missing gets the state `skipped` with the detail `repo missing`, and the job reports it. It never counts as a failure.
  - D-8: The lock file `job.lock` holds the pid and the start time as JSON. The job creates it with `O_EXCL`. A lock is stale when its pid does not run. The job removes a stale lock and creates its own. A live holder gives `ErrLocked`, which names the pid and the start time. The lock check uses an injected liveness function.
  - D-9: The job reaches the close and the reopen through the small interfaces `Closer`, `Reopener`, and `Reconciler`. Tests inject fakes and a fault hook.
  - D-10: `phase` reads `done` only when no session sits in `pending`, `closed`, or `reopen-failed`. Otherwise the job stays in `reopening` and exits 1.
- Deployment: a local binary built with `go build`. No packaging in this step.
- API versioning: not applicable

## Component Paths
- src/lifecycle/
- src/cli/
- docs/
- plan/
- ./product.yml

## Scope
- In: the `lifecycle` component, `ccl snapshot`, `ccl restore`, the job file, the lock, and the fault-injection tests.
- Out: the update and the restart job (step 9), the hub session, and any change to `close` or `resume`.
- Deferred: none

## Assumptions
- A pid that does not run holds no lock - impact if wrong: a reused pid keeps a stale lock until it ends. The error names the pid and start time, so the user can delete the file.
- `Resume` returns `ErrSessionOpen` when the session already runs - impact if wrong: a stop between `Resume` and the write could open a session twice. The test with a fake that models it pins the rule.

## Risks
- A stop between a reopen and its record opens a session twice - likelihood low, impact medium. D-6 closes it.
- Two jobs run together and close or open the same session - likelihood low, impact high. The lock refuses the second.
- A torn write loses the job file - likelihood low, impact high. Every write goes through a temp file and a rename.

## Dependencies
- Upstream: steps 3, 6, and 7 (`registry`, `sessions`, `resume`)
- Downstream: step 9 calls the job around an update.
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
Human confirmed this design before proceeding: draft-accepted (initiative) // Date and Time confirmed: 24 Nov 2026 @ 01:52 a.m. UTC
