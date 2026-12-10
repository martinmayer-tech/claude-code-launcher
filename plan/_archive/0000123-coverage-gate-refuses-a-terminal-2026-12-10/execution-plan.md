# Execution Plan - Coverage gate refuses a terminal

**Feature:** 0000123-coverage-gate-refuses-a-terminal
**Version:** 0.32.2
**Status:** active

## Active Skills

| Skill | Scope | Purpose |
|-------|-------|---------|
| none | plan | none |

## Functional Requirements Directory

| File | Requirement |
|------|-------------|
| [req-001-terminal-refusal.md](requirements/req-001-terminal-refusal.md) | The gate exits 2 on a terminal |

## Non-Functional Requirements

| ID | Category | Requirement | Target | Measurement |
|----|----------|-------------|--------|-------------|
| NFR-001 | Performance | A terminal call returns at once | under 1 second | test timeout |

## Test impact

| Cause | Test | Unit |
|-------|------|------|
| Backlog entry id 0000113 | none found | U1 |
| Script behaviour | `src/cli/gates_test.go` | U1 |

## Branch-point reads

| File | Commit read | Unit |
|------|-------------|------|
| `scripts/coverage-gate.sh` | 6d42d35 | U1 |
| `src/cli/gates_test.go` | 1aa1ca5 | U1 |
| `src/cli/component.yml` | 0f5ed06 | U2 |
| `src/cli/docs/test-coverage.md` | 0f5ed06 | U2 |
| `docs/architecture-overview.md` and the three other living docs | 0f5ed06 | U2 |

## Concurrency plan

| Unit | Depends on | Writes | Batch | Sequential reason | Shared resources |
|------|------------|--------|-------|-------------------|------------------|
| U1 | none | `scripts/coverage-gate.sh`, `src/cli/gates_test.go` | 1 | one unit changes the script | none |
| U2 | U1 | `src/cli/component.yml`, `src/cli/docs/test-coverage.md`, `src/cli/docs/quirks.md`, `docs/architecture-overview.md`, `docs/component-registry.md`, `docs/decisions-index.md`, `docs/dependency-graph.md` | 2 | the living docs describe U1 | none |

## Assumptions

| ID | Assumption | Impact if Wrong |
|----|------------|-----------------|
| A-001 | `script` gives the child a terminal on the CI runner | The test needs another route to a terminal |

## Open Questions

| ID | Question | Blocking |
|----|----------|----------|
| none | none | none |
