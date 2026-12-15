# Execution Plan - Resumed sessions show once

**Feature:** 0000130-resumed-sessions-show-once
**Version:** 0.36.1
**Status:** active

## Active Skills

| Skill | Scope | Purpose |
|-------|-------|---------|
| none | plan | none |

## Functional Requirements Directory

| File | Requirement |
|------|-------------|
| [req-001-hide-session-on-a-ccl-tty.md](requirements/req-001-hide-session-on-a-ccl-tty.md) | `External` hides a session file on a ccl row's tty |
| [req-002-row-follows-the-session-id.md](requirements/req-002-row-follows-the-session-id.md) | `Reconcile` stores the session id from that file |

## Non-Functional Requirements

| ID | Category | Requirement | Target | Measurement |
|----|----------|-------------|--------|-------------|
| NFR-001 | Performance | The probe reads one pid for each session file | 1 `ps` call per file | test with a counting prober |

## Test impact

| Cause | Test | Unit |
|-------|------|------|
| Backlog entry id 0000125 | none found | U1 |
| Reconcile and External behaviour | `src/registry/external_test.go`, `src/registry/reconcile_test.go` | U1, U2 |
| Default session source reads the real home folder | `src/cli/list_test.go`, `src/cli/restart_list_test.go` | U2 |
| Registry option list | `src/registry/registry_test.go` | U1 |

## Branch-point reads

| File | Commit read | Unit |
|------|-------------|------|
| `src/registry/external.go` | 6915f0d | U1 |
| `src/registry/external_test.go` | 6915f0d | U1 |
| `src/registry/registry.go` | bd07d18 | U1 |
| `src/registry/reconcile.go` | bd07d18 | U2 |
| `src/registry/reconcile_test.go` | fd65059 | U2 |
| `src/registry/component.yml` and the `docs/` of `registry` | bd07d18 | U3 |
| `docs/architecture-overview.md` and the other living docs | bd07d18 | U3 |

## Concurrency plan

| Unit | Depends on | Writes | Batch | Sequential reason | Shared resources |
|------|------------|--------|-------|-------------------|------------------|
| U1 | none | `src/registry/external.go`, `src/registry/external_test.go`, `src/registry/registry.go` | 1 | the probe is new | none |
| U2 | U1 | `src/registry/reconcile.go`, `src/registry/reconcile_test.go`, `src/cli/list_test.go`, `src/cli/restart_list_test.go` | 2 | it uses the probe from U1 | none |
| U3 | U2 | `src/registry/component.yml`, `src/registry/docs/quirks.md`, `src/registry/docs/interface-contract.md`, `src/registry/docs/test-coverage.md`, `docs/architecture-overview.md`, `docs/component-registry.md`, `docs/decisions-index.md`, `docs/dependency-graph.md`, `docs/about.md`, `product.yml` | 3 | the living docs describe U1 and U2 | none |

## Assumptions

| ID | Assumption | Impact if Wrong |
|----|------------|-----------------|
| A-001 | A resume inside Claude Code keeps the process, its pid, and its tty | The match finds nothing and the second row stays |
| A-002 | `ps -o tty=,command= -p {pid}` gives the tty name and command line on macOS | The probe returns an error and the match stops |

## Open Questions

| ID | Question | Blocking |
|----|----------|----------|
| none | none | none |
