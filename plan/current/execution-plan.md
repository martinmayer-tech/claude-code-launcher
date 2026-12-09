# Execution Plan - Clear exited sessions

**Feature:** 0000110-clear-exited-sessions
**Version:** 0.30.0
**Status:** active

## Active Skills

None.

## Functional Requirements Directory

| File | Requirement |
|------|------------|
| [req-001-prune-exited.md](requirements/req-001-prune-exited.md) | `sessions.PruneExited`, `ccl list --prune`, and the 7-day drop in `ccl list` |
| [req-002-backend-forget.md](requirements/req-002-backend-forget.md) | `Backend.DropOld`, `Backend.Forget`, and the `cli` implementation |
| [req-003-x-key.md](requirements/req-003-x-key.md) | The `x` key, its confirmation, and the first-load drop |

## Non-Functional Requirements

| ID | Category | Requirement | Target | Measurement |
|----|----------|------------|--------|-------------|
| NFR-001 | Quality | Package coverage stays above the module gate | At least 80% | `scripts/coverage-gate.sh 80` |

## Component Interactions

```mermaid
flowchart LR
    T[tui] -->|DropOld, Forget| C[cli]
    C -->|PruneExited| S[sessions]
    S -->|Remove| R[registry]
```

## Units

| Unit | Work | Requirement |
|------|------|-------------|
| u1-prune-exited | `sessions.PruneExited`, `ccl list --prune`, the 7-day drop, and the help page, with tests | REQ-001 |
| u2-backend-forget | `Backend.DropOld` and `Backend.Forget`, the `cli` implementation, and the fake in the `tui` tests | REQ-002 |
| u3-x-key | The `x` key, its confirmation, and the first-load drop | REQ-003 |
| u4-living-docs | Component manifests, component docs, the user guide, and the architecture records | all |

## Test impact

| Cause | Test | Unit |
|-------|------|------|
| Backlog entry id 0000105 | none found | u1 |
| New test file | none found | u1 |
| New `Backend` methods | `fakeBackend` in `src/tui/model_test.go` | u2 |
| New key in the help view | help and footer tests in `src/tui/model_test.go` | u3 |
| `list` usage change | `src/cli/list_test.go` and `src/cli/help_test.go` | u1 |

## Branch-point reads

| File | Commit read | Unit |
|------|-------------|------|
| `src/sessions/prune.go` | 79351a1 | u1 |
| `src/cli/list.go` | ee22f29 | u1 |
| `src/cli/list_test.go` | fd65059 | u1 |
| `src/cli/help.go` | 8955e8c | u1 |
| `src/tui/backend.go` | 8955e8c | u2 |
| `src/tui/model_test.go` | 8955e8c | u2 |
| `src/cli/tui_backend.go` | 99cf8b9 | u2 |
| `src/tui/keys.go` | 99cf8b9 | u3 |
| `src/tui/model.go` | 8955e8c | u3 |
| `docs/user-guide.md` | 8955e8c | u4 |
| `src/sessions/component.yml` | ee22f29 | u4 |
| `src/tui/component.yml` | 8955e8c | u4 |
| `src/cli/component.yml` | 8955e8c | u4 |

## Concurrency plan

| Unit | Depends on | Writes | Batch | Sequential reason | Shared resources |
|------|-----------|--------|-------|-------------------|------------------|
| u1 | none | `src/sessions/prune_exited.go`, `src/sessions/prune_exited_test.go`, `src/cli/list.go`, `src/cli/list_test.go`, `src/cli/help.go` | 1 | u2 calls the prune that u1 adds | none |
| u2 | u1 | `src/tui/backend.go`, `src/tui/model_test.go`, `src/cli/tui_backend.go`, `src/cli/tui_forget.go`, `src/cli/tui_forget_test.go` | 2 | it changes the interface that u3 calls | none |
| u3 | u2 | `src/tui/keys.go`, `src/tui/model.go`, `src/tui/forget_test.go` | 3 | it shares the `tui` package build with u2 | none |
| u4 | u1, u2, u3 | `docs/user-guide.md`, `src/sessions/component.yml`, `src/tui/component.yml`, `src/cli/component.yml`, and the `interface-contract.md` and `test-coverage.md` of those components | 4 | it describes the finished behaviour | none |

## Assumptions

| ID | Assumption | Impact if Wrong |
|----|-----------|----------------|
| A-001 | `updatedAt` stays fixed once a session reads `exited` | The 7-day clock restarts |

## Open Questions

None.
