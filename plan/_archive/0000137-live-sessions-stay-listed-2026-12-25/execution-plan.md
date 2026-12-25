# Execution Plan - Live sessions stay listed

**Feature:** 0000137-live-sessions-stay-listed
**Version:** 0.36.6
**Status:** active

## Active Skills

| Skill | Scope | Purpose |
|-------|-------|---------|
| none | plan | none |

## Functional Requirements Directory

| File | Requirement |
|------|-------------|
| [req-001-cli-tests-use-a-temporary-home.md](requirements/req-001-cli-tests-use-a-temporary-home.md) | The cli tests use a temporary home |
| [req-002-exited-row-returns-for-its-own-session.md](requirements/req-002-exited-row-returns-for-its-own-session.md) | An exited row returns for its own session |
| [req-003-only-live-rows-hide-an-external-session.md](requirements/req-003-only-live-rows-hide-an-external-session.md) | Only live rows hide an external session |

## Non-Functional Requirements

| ID | Category | Requirement | Target | Measurement |
|----|----------|-------------|--------|-------------|
| NFR-001 | Performance | The return adds no process call to a reconcile | 0 new `ps` calls | test with a counting prober |

## Test impact

| Cause | Test | Unit |
|-------|------|------|
| Backlog entry ids 0000135 and 0000136 | none found | U1, U2 |
| New test files | none. Each unit adds tests to existing files | U1, U2 |
| `TestMain` changes `HOME` for the cli package | every test in `src/cli`, including `restart_reopen_test.go` and `install_test.go` | U1 |
| Reconcile behaviour for an exited row | `TestReq002AnExitedEntryNeverTakesAnID`, `TestReq001FailedCheckLeavesExitedRowAlone` | U2 |
| External rule for an exited row | `TestReq001ExternalDropsASessionThatAnEntryHolds`, `TestReq001ExternalKeepsASessionOnTheTTYOfAnExitedEntry` | U2 |

## Branch-point reads

| File | Commit read | Unit |
|------|-------------|------|
| `src/cli/main_test.go` | f120731 | U1 |
| `src/cli/snapshot_test.go` | ee22f29 | U1 |
| `src/registry/reconcile.go` | b0657ef | U2 |
| `src/registry/reconcile_test.go` | 35dc1ed | U2 |
| `src/registry/external.go` | 35dc1ed | U2 |
| `src/registry/external_test.go` | 35dc1ed | U2 |
| `src/registry/component.yml` and the `docs/` of `registry` | b0657ef | U3 |
| `src/cli/docs/test-coverage.md` | 233bbb9 | U3 |
| `docs/architecture-overview.md` and the other living docs | 233bbb9 | U3 |

## Concurrency plan

| Unit | Depends on | Writes | Batch | Sequential reason | Shared resources |
|------|------------|--------|-------|-------------------|------------------|
| U1 | none | `src/cli/main_test.go`, `src/cli/snapshot_test.go` | 1 | none | none |
| U2 | none | `src/registry/reconcile.go`, `src/registry/reconcile_test.go`, `src/registry/external.go`, `src/registry/external_test.go` | 1 | none | none |
| U3 | U1, U2 | `src/registry/component.yml`, `src/registry/docs/quirks.md`, `src/registry/docs/interface-contract.md`, `src/registry/docs/test-coverage.md`, `src/cli/docs/test-coverage.md`, `docs/architecture-overview.md`, `docs/component-registry.md`, `docs/decisions-index.md`, `docs/dependency-graph.md` | 2 | the living docs describe U1 and U2 | none |

## Assumptions

| ID | Assumption | Impact if Wrong |
|----|------------|-----------------|
| A-001 | A temporary `HOME` moves the ccl data folder on macOS | The guard fails the package |
| A-002 | A resumed session keeps its pid and tty | The row stays `exited`, as it does now |

## Open Questions

| ID | Question | Blocking |
|----|----------|----------|
| none | none | none |
