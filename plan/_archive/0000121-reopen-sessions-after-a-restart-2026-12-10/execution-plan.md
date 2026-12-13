# Execution Plan - Reopen sessions after a restart

**Feature:** 0000121-reopen-sessions-after-a-restart
**Version:** 0.35.0
**Status:** active

## Active Skills

None.

## Functional Requirements Directory

| File | Requirement |
|------|------------|
| [req-001-mark-ended-sessions.md](requirements/req-001-mark-ended-sessions.md) | Mark the sessions that a restart ended |
| [req-002-reopen-ended-sessions.md](requirements/req-002-reopen-ended-sessions.md) | Reopen the marked sessions |

## Non-Functional Requirements

| ID | Category | Requirement | Target | Measurement |
|----|----------|------------|--------|-------------|
| NFR-001 | Quality | Coverage stays above the module gate | At least 80% | `scripts/coverage-gate.sh 80` |
| NFR-002 | Performance | A reconcile with no ending session reads no boot time | 0 runs | Unit test |

## Data Model Summary

| Entity | Owner Component | Key Fields | Relationships |
|--------|----------------|------------|--------------|
| Entry | registry | `endedAtRestart` | none |

## Component Interactions

```mermaid
flowchart LR
    T[tui] -->|Restore| C[cli]
    C -->|Reconcile| R[registry]
    C -->|job lock| L[lifecycle]
    C -->|Resume| S[resume]
    S -->|clear flag| R
```

## Units

| Unit | Work | Requirement |
|------|------|-------------|
| u1-registry-flag | The field, the boot time source, and `Reconcile` | REQ-001 |
| u2-resume-lock | Ignore the reused tty of an exited entry on resume, and run work under the job lock. The registry clears the flag when an entry turns live | REQ-002 |
| u3-cli-reopen | The reopen, `ccl restore`, `ccl list`, the backend, and the help pages | REQ-001, REQ-002 |
| u4-tui-offer | The status line and the `R` guard | REQ-002 |
| u5-living-docs | Manifests, component docs, the user guide, and the architecture records | all |

## Test impact

| Cause | Test | Unit |
|-------|------|------|
| Backlog entry id 0000117 | none found | u1 |
| Restore command output | `src/cli/restore_test.go` | u3 |
| List status column | `src/cli/list_test.go` | u3 |
| TUI restore key | `src/tui/` tests with `fakeBackend` | u4 |
| New test file | none found | u1 |

## Branch-point reads

| File | Commit read | Unit |
|------|-------------|------|
| `src/registry/registry.go` | f120731 | u1 |
| `src/registry/reconcile.go` | fd65059 | u1 |
| `src/registry/boot.go` | new | u1 |
| `src/resume/resume.go` | 6f61aef | u2 |
| `src/lifecycle/lock.go` | 6d42d35 | u2 |
| `src/cli/restore.go` | 6d42d35 | u3 |
| `src/cli/list.go` | 546f958 | u3 |
| `src/cli/tui_backend.go` | 546f958 | u3 |
| `src/cli/help.go` | 546f958 | u3 |
| `src/tui/backend.go` | 546f958 | u4 |
| `src/tui/model.go` | 546f958 | u4 |
| `docs/user-guide.md` | 546f958 | u5 |
| `docs/decisions-index.md` | 546f958 | u5 |
| `docs/architecture-overview.md` | 546f958 | u5 |

## Concurrency plan

| Unit | Depends on | Writes | Batch | Sequential reason | Shared resources |
|------|-----------|--------|-------|-------------------|------------------|
| u1-registry-flag | none | `src/registry/` | 1 | every other unit reads its field | none |
| u2-resume-lock | u1-registry-flag | `src/resume/`, `src/lifecycle/` | 2 | u3 calls both | none |
| u3-cli-reopen | u1-registry-flag, u2-resume-lock | `src/cli/` | 3 | it needs the field and the lock | none |
| u4-tui-offer | u3-cli-reopen | `src/tui/` | 4 | the backend fills its field | none |
| u5-living-docs | u1-registry-flag, u2-resume-lock, u3-cli-reopen, u4-tui-offer | `docs/`, manifests, and component docs | 5 | it describes the finished behaviour | none |

## Assumptions

| ID | Assumption | Impact if Wrong |
|----|-----------|----------------|
| A-001 | One flagged session reads in the singular | One text change |
| A-002 | `ccl restore` exits 1 when a flagged session does not reopen | A script sees a failure |

## Open Questions

None.
