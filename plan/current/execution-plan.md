# Execution Plan - Waiting sessions show how long

**Feature:** 0000120-waiting-sessions-show-how-long
**Version:** 0.34.0
**Status:** active

## Active Skills

None.

## Functional Requirements Directory

| File | Requirement |
|------|------------|
| [req-001-external-wait-start.md](requirements/req-001-external-wait-start.md) | The start time of an external session |
| [req-002-tui-wait-time.md](requirements/req-002-tui-wait-time.md) | The wait text and the TUI row |
| [req-003-list-wait-time.md](requirements/req-003-list-wait-time.md) | The list column, the JSON, and the backend |

## Non-Functional Requirements

| ID | Category | Requirement | Target | Measurement |
|----|----------|------------|--------|-------------|
| NFR-001 | Quality | Coverage stays above the module gate | At least 80% | `scripts/coverage-gate.sh 80` |
| NFR-002 | Performance | A refresh gains no process run and no second file read for the wait | 0 | Code review |

## Component Interactions

```mermaid
flowchart LR
    F[session files] --> R[registry]
    R -->|StatusUpdatedAt, updatedAt| C[cli]
    C -->|WaitingSince| T[tui]
```

## Units

| Unit | Work | Requirement |
|------|------|-------------|
| u1-registry-wait-start | The decoded field and its tests | REQ-001 |
| u2-tui-wait-text | The field, the text, the row, and tests | REQ-002 |
| u3-cli-wait-time | The backend, the list column, the JSON, the help page, and tests | REQ-003 |
| u4-living-docs | Component manifests, component docs, the user guide, and the architecture records | all |

## Test impact

| Cause | Test | Unit |
|-------|------|------|
| Backlog entry id 0000116 | none found | u1 |
| New session file field | `src/registry/external_test.go` | u1 |
| Waiting badge text | `src/tui/waiting_test.go`, `src/tui/colour_test.go` | u2 |
| List status column | `src/cli/list_test.go`, `src/cli/external_test.go` | u3 |
| New test file | none found | u1 |

## Branch-point reads

| File | Commit read | Unit |
|------|-------------|------|
| `src/registry/external.go` | f120731 | u1 |
| `src/registry/external_test.go` | f120731 | u1 |
| `src/tui/backend.go` | 959e4f1 | u2 |
| `src/tui/theme.go` | f3aed55 | u2 |
| `src/tui/layout.go` | 959e4f1 | u2 |
| `src/tui/model.go` | 959e4f1 | u2 |
| `src/cli/tui_backend.go` | 0f5ed06 | u3 |
| `src/cli/list.go` | f120731 | u3 |
| `src/cli/help.go` | 959e4f1 | u3 |
| `docs/user-guide.md` | 959e4f1 | u4 |
| `src/registry/component.yml` | f120731 | u4 |
| `src/cli/component.yml` | 959e4f1 | u4 |
| `src/tui/component.yml` | 959e4f1 | u4 |
| `src/registry/docs/quirks.md` | f120731 | u4 |
| `src/registry/docs/interface-contract.md` | f120731 | u4 |
| `src/cli/docs/interface-contract.md` | 959e4f1 | u4 |
| `src/tui/docs/interface-contract.md` | 959e4f1 | u4 |
| `docs/decisions-index.md` | 959e4f1 | u4 |
| `docs/architecture-overview.md` | 959e4f1 | u4 |

## Concurrency plan

| Unit | Depends on | Writes | Batch | Sequential reason | Shared resources |
|------|-----------|--------|-------|-------------------|------------------|
| u1 | none | `src/registry/external.go`, `src/registry/external_test.go` | 1 | u2 and u3 build on its field | none |
| u2 | u1 | `src/tui/backend.go`, `src/tui/layout.go`, `src/tui/model.go`, `src/tui/theme.go`, `src/tui/wait.go`, `src/tui/wait_test.go` | 2 | u3 uses the function that u2 adds | none |
| u3 | u1, u2 | `src/cli/list.go`, `src/cli/tui_backend.go`, `src/cli/help.go`, `src/cli/wait_test.go` | 3 | it needs the field and the function | none |
| u4 | u1, u2, u3 | `docs/user-guide.md`, `docs/decisions-index.md`, `docs/architecture-overview.md`, the `component.yml` and docs of `registry`, `cli`, and `tui` | 4 | it describes the finished behaviour | none |

## Assumptions

| ID | Assumption | Impact if Wrong |
|----|-----------|----------------|
| A-001 | Nothing rewrites a waiting entry in `sessions.json` | The wait time restarts |
| A-002 | `statusUpdatedAt` marks the last status change | An external wait time reads wrong |

## Open Questions

None.
