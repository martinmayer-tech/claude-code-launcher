# Execution Plan - Launcher cleanup and doctor auth detail

> Every requirement traces to a user story or acceptance criterion.

**Skill:** [plan](../skills/ravintio-plan/SKILL.md)
**Feature:** 0000054-launcher-cleanup
**Version:** 0.12.5
**Status:** active

## Active Skills

None.

## Functional Requirements Directory

| File | Requirement |
|------|------------|
| [req-001-launcher-cleanup.md](requirements/req-001-launcher-cleanup.md) | Remove the launcher of an ended session from `ccl list` and `ccl close` |
| [req-002-auth-detail.md](requirements/req-002-auth-detail.md) | Print `logged in with {authMethod}` for the `claude-auth` check |

## Non-Functional Requirements

| ID | Category | Requirement | Target | Measurement |
|----|----------|------------|--------|-------------|
| NFR-001 | Safety | The prune never removes a launcher younger than the cut-off | 1 minute | Unit test with a fresh file |
| NFR-002 | Safety | A failed window list removes nothing | 0 files removed | Unit test with `Fake.ListErr` |
| NFR-003 | Security | The prune removes only regular files named `launcher-{uuid}.sh` | 0 other files removed | Unit test with a symlink and a stray file |

## API Summary

No HTTP API. The Go API gains two functions.

| Function | Description | Feature |
|----------|-------------|---------|
| `terminal.PruneLaunchers(dir, keep, olderThan)` | Remove launchers outside `keep` and older than `olderThan` | REQ-001 |
| `sessions.PruneLaunchers(ctx, dir, lister, entries, now)` | Build `keep` from live windows and entries, then call the terminal prune | REQ-001 |

## Data Model Summary

No schema change.

| Entity | Owner Component | Key Fields | Relationships |
|--------|----------------|------------|--------------|
| Launcher file | terminal | `launcher-{uuid}.sh` | The uuid is the last part of the window title |

## Component Interactions

```mermaid
flowchart LR
    A[cli] -->|call| B[sessions]
    B -->|call| C[terminal]
    A -->|Reconcile| D[registry]
```

## Test impact

| Cause | Test | Unit |
|-------|------|------|
| Backlog entry id 0000047 | none found | U5 |
| New test file | `src/cli/gates_test.go` and the file gates in `scripts/file-gates.sh` | U1, U2 |
| Reference file edit | none found | U5 |

## Branch-point reads

The base is the local branch `initiative/0000041-projects-and-tui`. The agent read it with `git log -1`.

| File | Commit read | Unit |
|------|-------------|------|
| `src/terminal/launcher.go` | 6d42d35 (local) | U1 |
| `src/terminal/terminal.go` | 6d42d35 (local) | U1 |
| `src/sessions/prune.go` | new | U2 |
| `src/cli/list.go` | 6d42d35 (local) | U3 |
| `src/cli/close.go` | 6d42d35 (local) | U3 |
| `src/cli/doctor_checks.go` | 6d42d35 (local) | U4 |
| `src/terminal/docs/interface-contract.md` | 17dfa49 (local) | U5 |

## Concurrency plan

| Unit | Depends on | Writes | Batch | Sequential reason | Shared resources |
|------|-----------|--------|-------|-------------------|------------------|
| U1 | none | `src/terminal/launcher.go`, `src/terminal/terminal.go`, `src/terminal/prune_test.go` | 1 | none | none |
| U4 | none | `src/cli/doctor_checks.go`, `src/cli/doctor_checks_test.go` | 1 | none | none |
| U2 | U1 | `src/sessions/prune.go`, `src/sessions/prune_test.go` | 2 | Calls the U1 function | none |
| U3 | U2 | `src/cli/list.go`, `src/cli/close.go`, `src/cli/list_test.go`, `src/cli/close_test.go` | 3 | Calls the U2 function | none |
| U5 | U3, U4 | component docs, `component.yml` files, `docs/` | 4 | Describes the final code | none |

## Assumptions

| ID | Assumption | Impact if Wrong |
|----|-----------|----------------|
| A-001 | The window title carries the launcher uuid | The prune keeps or removes the wrong launcher |
| A-002 | `claude auth status` prints JSON with `loggedIn` and `authMethod` | The detail falls back to the raw first line |

## Open Questions

None.

## Units

| Unit | Work |
|------|------|
| U1 | The terminal prune and `LauncherUUID` |
| U2 | The sessions keep set and prune |
| U3 | The wiring in `ccl list` and `ccl close` |
| U4 | The `claude-auth` detail |
| U5 | Component docs, manifests, and the changelog entry |
