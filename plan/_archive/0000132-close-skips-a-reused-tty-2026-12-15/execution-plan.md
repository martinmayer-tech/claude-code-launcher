# Execution Plan - Close skips a reused tty

**Feature:** 0000132-close-skips-a-reused-tty
**Version:** 0.36.1
**Status:** active

## Active Skills

| Skill | Scope | Purpose |
|-------|-------|---------|
| none | plan | none |

## Functional Requirements Directory

| File | Requirement |
|------|-------------|
| [req-001-exited-row-skips-the-tty-lookup.md](requirements/req-001-exited-row-skips-the-tty-lookup.md) | An exited row finds its window by window id and title |

## Non-Functional Requirements

| ID | Category | Requirement | Target | Measurement |
|----|----------|-------------|--------|-------------|
| NFR-001 | Quality | The `sessions` package keeps its statement coverage | at least 80% | `go tool cover -func` through `scripts/coverage-gate.sh` |

## Test impact

| Cause | Test | Unit |
|-------|------|------|
| Backlog entry id 0000126 | none found | U1 |
| `findWindow` behaviour | `src/sessions/close_test.go`, `src/sessions/prune_test.go`, `src/sessions/prune_exited_test.go` | U1 |
| `Closer.Close` callers | `src/cli/close_test.go` | U1 |

## Branch-point reads

| File | Commit read | Unit |
|------|-------------|------|
| `src/sessions/close.go` | ee22f29 | U1 |
| `src/sessions/close_test.go` | ee22f29 | U1 |
| `src/sessions/component.yml` | ec498af | U2 |
| `src/sessions/docs/test-coverage.md` | ec498af | U2 |
| `src/sessions/docs/quirks.md` | 6d42d35 | U2 |
| `docs/architecture-overview.md` and the three other living docs | bd07d18 | U2 |

## Concurrency plan

| Unit | Depends on | Writes | Batch | Sequential reason | Shared resources |
|------|------------|--------|-------|-------------------|------------------|
| U1 | none | `src/sessions/close.go`, `src/sessions/close_test.go` | 1 | one unit changes the lookup | none |
| U2 | U1 | `src/sessions/component.yml`, `src/sessions/docs/test-coverage.md`, `src/sessions/docs/quirks.md`, `docs/architecture-overview.md`, `docs/component-registry.md`, `docs/decisions-index.md`, `docs/dependency-graph.md` | 2 | the living docs describe U1 | none |

## Assumptions

| ID | Assumption | Impact if Wrong |
|----|------------|-----------------|
| A-001 | The title of a ccl window keeps the `ccl:{name}:` prefix after the session exits | An exited row finds no window and the close only marks the row |

## Open Questions

| ID | Question | Blocking |
|----|----------|----------|
| none | none | none |
