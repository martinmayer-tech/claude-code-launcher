# Execution Plan - Restart mark survives a failed check

**Feature:** 0000131-restart-mark-survives-a-failed-check
**Version:** 0.36.4
**Status:** active

## Active Skills

| Skill | Scope | Purpose |
|-------|-------|---------|
| none | plan | none |

## Functional Requirements Directory

| File | Requirement |
|------|-------------|
| [req-001-failed-check-keeps-the-restart-mark.md](requirements/req-001-failed-check-keeps-the-restart-mark.md) | A failed check keeps the restart mark |

## Non-Functional Requirements

| ID | Category | Requirement | Target | Measurement |
|----|----------|-------------|--------|-------------|
| NFR-001 | Quality | The `registry` package keeps its statement coverage | at least 80% | `go tool cover -func` through `scripts/coverage-gate.sh` |

## Test impact

| Cause | Test | Unit |
|-------|------|------|
| Backlog entry id 0000127 | none found | U1 |
| `Reconcile` restart rule | `src/registry/restart_test.go`, `src/registry/reconcile_test.go` | U1 |
| `Reconcile` callers | `src/cli/restart_list_test.go`, `src/cli/restart_tui_sessions_test.go` | U1 |

## Branch-point reads

| File | Commit read | Unit |
|------|-------------|------|
| `src/registry/reconcile.go` | 90a08b2 | U1 |
| `src/registry/restart_test.go` | bd07d18 | U1 |
| `src/registry/reconcile_test.go` | 90a08b2 | U1 |
| `src/registry/component.yml` | 90a08b2 | U2 |
| `src/registry/docs/test-coverage.md` | 90a08b2 | U2 |
| `src/registry/docs/quirks.md` | 90a08b2 | U2 |
| `docs/architecture-overview.md` and the three other living docs | 90a08b2 | U2 |

## Concurrency plan

| Unit | Depends on | Writes | Batch | Sequential reason | Shared resources |
|------|------------|--------|-------|-------------------|------------------|
| U1 | none | `src/registry/reconcile.go`, `src/registry/restart_test.go`, `src/registry/reconcile_test.go` | 1 | one unit changes the rule | none |
| U2 | U1 | `src/registry/component.yml`, `src/registry/docs/test-coverage.md`, `src/registry/docs/quirks.md`, `docs/architecture-overview.md`, `docs/component-registry.md`, `docs/decisions-index.md`, `docs/dependency-graph.md` | 2 | the living docs describe U1 | none |

## Assumptions

| ID | Assumption | Impact if Wrong |
|----|------------|-----------------|
| A-001 | A session whose check failed after a boot was live before it | A row that never ran gains the mark and `ccl restart` reopens it |

## Open Questions

| ID | Question | Blocking |
|----|----------|----------|
| none | none | none |
