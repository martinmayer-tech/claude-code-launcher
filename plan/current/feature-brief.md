---
title: "Feature Brief - Snapshot, close all, and restore"
summary: "ccl snapshot closes every session and records them in a job file. ccl restore reopens each one exactly once, even after an interruption."
status: "approved"
version: "0.8.0"
---
# Feature Brief - Snapshot, close all, and restore

**Feature ID:** 0000016-snapshot-restore

## Business Goal

Restart, update, and reboot all need one safe way to close every session and reopen it later. A job records the running sessions, closes them, and reopens each one by resume. If the job stops at any point, the next run finishes it and never opens a session twice.

## Features

| Feature | User Stories | Priority | Wave |
|---------|-------------|----------|------|
| Job state and lock | As a maintainer, I need a job file that records each phase and a lock that names its holder, so that a stopped job can finish and two jobs never run together. | must-have | 1 |
| Snapshot and close all | As an operator, I run `ccl snapshot`, so that every running session except the hub is recorded and closed. | must-have | 1 |
| Restore | As an operator, I run `ccl restore`, so that every recorded session reopens exactly once, and an interrupted job finishes. | must-have | 1 |

## Waves

One wave. The three features ship together.

## Target Architecture

### Components

| Component | Type | New or Existing | Responsibility |
|-----------|------|-----------------|---------------|
| lifecycle | component-pack | new | Own the job file and the lock. Run the snapshot, close, and reopen phases. |
| cli | component-pack | existing | Register `ccl snapshot` and `ccl restore`, and print the results. |
| sessions | component-pack | existing | Close one session. Unchanged. |
| resume | component-pack | existing | Reopen one session. Unchanged. |
| registry | component-pack | existing | Reconcile and list entries. Unchanged. |

### Data Ownership

| Data Store | Owner Component | Shared With |
|------------|----------------|-------------|
| `job.json` and `job.lock` | lifecycle | none |
| `sessions.json` | registry | none. `lifecycle` reads it through the registry API. |

### Integration Points

| From | To | Method | Contract |
|------|-----|--------|----------|
| cli | lifecycle | Go package call | `lifecycle.Job.Snapshot` and `lifecycle.Job.Restore` |
| lifecycle | sessions | Go interface call | `Close` |
| lifecycle | resume | Go interface call | `Resume` |
| lifecycle | registry | Go interface call | `Reconcile` |

## Stack

| Concern | Decision |
|---------|----------|
| Language | Go, with the standard library only |
| Runtime | Go binary on macOS |
| Framework | none |
| Frontend | none |
| Database | none |
| ORM | none |
| Testing | `testing` from the standard library |
| IaC | none |
| Cloud | none |
| Compute | none |
| CI | GitHub Actions on `macos-latest` |
| Build target | local |

## Scope Boundaries

### In Scope
- A `lifecycle` component with the job file `job.json` and the lock file `job.lock`.
- The phases `snapshotted`, `closed`, `reopening`, and `done`, each written atomically before the next action.
- A lock that holds the pid and the start time, and a reclaim of a stale lock.
- `ccl snapshot [--json]` and `ccl restore [--json]`.
- A skip, with a report, for a session whose repo folder is missing.
- Fault-injection tests that stop the job after each phase.

### Out of Scope
- The update and the restart as a launchd job. Step 9 owns them and calls the job.
- The hub session. The snapshot leaves it alone, as `ccl close --all` does.
- A change to how `close` or `resume` work.

### Deferred
- None.

## Non-Functional Requirements

| NFR | Target | Measurement |
|-----|--------|-------------|
| Test coverage | 80% of statements or more | `go tool cover -func` total in CI |
| Dependencies | Zero third-party Go modules | `go.mod` holds no `require` line |
| Idempotence | A job stopped after any phase reopens each session exactly once | Fault-injection tests |
| Test speed | No test waits on a real timer | The tests inject a clock and fakes |

## Constraints and Assumptions

### Constraints
- Standard library only (ADR-0000001).
- Each command registers from `init` in `src/cli/` (ADR-0000002).
- `lifecycle` writes `sessions.json` through no path. It closes and reopens through `sessions` and `resume`, which write through the registry API.

### Assumptions
- A process that no longer runs holds no lock, so a lock that names a dead pid is stale.
- `resume.Resumer.Resume` refuses with `ErrSessionOpen` when the session already runs.

## Scenario Paths

**Happy path:**

> The user runs `ccl snapshot`. The job records three running sessions, closes them, and prints each result. Later the user runs `ccl restore`. Each session reopens in a new window and the job reads `done`.

**First-run path:**

> No job file exists. `ccl restore` prints that no job is waiting and exits 0. `ccl snapshot` with no running session writes a job with no sessions.

**Error / sad path:**

> A repo folder is gone. The restore skips that session and reports it. A close that fails leaves that session running and reports it. A reopen that fails keeps the job open, and the next `ccl restore` retries it.

**Cross-session continuity:**

> The process stops after any phase. The next `ccl restore` reads the job file, finishes the remaining phases, and reopens each session exactly once. Step 9 calls the same job around an update.

## Acceptance Criteria

- [ ] A job stopped after any phase reopens each snapshot session exactly once when it runs again.
- [ ] Each phase reaches `job.json` before the next action starts.
- [ ] A second job refuses while a live process holds the lock, and takes over a stale lock.
- [ ] The job skips a session whose repo folder is missing, and reports it.
- [ ] `ccl snapshot` skips the hub and any session that is not running.
- [ ] Statement coverage is 80% or more.
