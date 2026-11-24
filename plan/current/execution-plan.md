# Execution Plan - Snapshot, close all, and restore

> Every requirement traces to a user story or acceptance criterion.

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000016-snapshot-restore
**Version:** 0.8.0
**Status:** active

## Active Skills

| Skill | Scope | Purpose |
|-------|-------|---------|
| none | plan | No capability skill applies. |

## Functional Requirements Directory

Functional requirements live in `plan/current/requirements/`.

| File | Requirement |
|------|------------|
| [req-001-job-state-and-lock.md](requirements/req-001-job-state-and-lock.md) | The job file, the phases, and the lock |
| [req-002-snapshot-and-close.md](requirements/req-002-snapshot-and-close.md) | `ccl snapshot` records and closes the sessions |
| [req-003-restore.md](requirements/req-003-restore.md) | `ccl restore` reopens each session exactly once |

## Non-Functional Requirements

| ID | Category | Requirement | Target | Measurement |
|----|----------|------------|--------|-------------|
| NFR-001 | Quality | Statement coverage of the module | 80% or more | `go tool cover -func` total in CI |
| NFR-002 | Supply chain | Third-party Go modules | 0 | `go.mod` holds no `require` line |
| NFR-003 | Idempotence | Opens of one snapshot session across any stopped and rerun job | 1 | Fault-injection tests stop the job after each phase |
| NFR-004 | Test speed | Real timers in the tests | 0 | The tests use fakes and an injected liveness check |

## API Summary

`ccl snapshot` and `ccl restore` are commands, not HTTP endpoints. The component has no OpenAPI spec.

| Command | Description | Requirement |
|---------|-------------|-------------|
| `ccl snapshot [--json]` | Record the running sessions and close them | REQ-002 |
| `ccl restore [--json]` | Finish any open job and reopen each session | REQ-003 |

## Data Model Summary

`lifecycle` owns the job file. It reads registry entries through the registry API and writes none. The schema is in `src/lifecycle/docs/data-contract.md`.

| Entity | Owner Component | Key Fields | Relationships |
|--------|----------------|------------|--------------|
| Job | lifecycle | `phase`, `startedAt`, `sessions` | Holds one record for each snapshot session |
| Job session | lifecycle | `name`, `repoPath`, `sessionId`, `state` | Copies a registry entry |
| Job lock | lifecycle | `pid`, `startedAt` | none |

## Component Interactions

```mermaid
flowchart LR
    C[cli: snapshot.go and restore.go] -->|Snapshot, Restore| L[lifecycle]
    L -->|Reconcile| G[registry]
    L -->|Close| S[sessions]
    L -->|Resume| R[resume]
```

## Test impact

| Cause | Test | Unit |
|-------|------|------|
| Backlog entry id 0000017 | none found. | U5 |
| New test file | none found. The repo's own tests live beside the Go code. | U1 |
| Skill count, skill-text budget, size cap | none found. The run edits no skill. | none |
| Workflow job or step edit | none found. The run edits no workflow. | none |
| Reference file edit | none found. | none |

## Branch-point reads

Read from the local initiative branch at commit `387a312`. `origin/initiative/0000001-initial-build` carries the same tip.

| File | Commit read | Unit |
|------|-------------|------|
| `src/lifecycle/*.go` | new | U1 |
| `src/cli/snapshot.go` and `src/cli/restore.go` | new | U3 |
| `src/lifecycle/docs/*` and `src/lifecycle/component.yml` | new | U4 |
| `src/cli/component.yml` and `src/cli/docs/*` | 387a312 | U5 |
| `product.yml` | 387a312 | U5 |
| `docs/component-registry.md` | 387a312 | U5 |
| `docs/dependency-graph.md` | 387a312 | U5 |
| `docs/architecture-overview.md` | 387a312 | U5 |
| `docs/decisions-index.md` | 387a312 | U5 |

## Concurrency plan

U1 writes the state and lock code. U2 writes the job. U3 writes the commands. U4 writes the component docs. U5 writes the living docs.

| Unit | Depends on | Writes | Batch | Sequential reason | Shared resources |
|------|-----------|--------|-------|-------------------|------------------|
| U1 | none | `src/lifecycle/state.go`, `src/lifecycle/lock.go`, `src/lifecycle/state_test.go`, `src/lifecycle/lock_test.go` | 1 | The job code builds on it. | none |
| U2 | U1 | `src/lifecycle/job.go`, `src/lifecycle/job_test.go` | 2 | The job calls the state and the lock. | none |
| U3 | U2 | `src/cli/snapshot.go`, `src/cli/restore.go`, `src/cli/snapshot_test.go`, `src/cli/restore_test.go` | 3 | The commands call the job. | none |
| U4 | U2 | `src/lifecycle/docs/*`, `src/lifecycle/component.yml` | 3 | The docs describe the finished code. | none |
| U5 | U3, U4 | `docs/*`, `src/cli/component.yml`, `src/cli/docs/*`, `product.yml` | 4 | The living docs describe the finished code. | none |

## Assumptions

| ID | Assumption | Impact if Wrong |
|----|-----------|----------------|
| A-001 | A pid that does not run holds no lock. | A reused pid keeps a stale lock until it ends. |
| A-002 | `Resume` returns `ErrSessionOpen` while the session runs. | A stop between the reopen and the write could open a session twice. |

## Open Questions

None.
