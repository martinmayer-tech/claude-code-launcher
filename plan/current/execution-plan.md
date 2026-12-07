# Execution Plan - Sessions match by session id

**Feature:** 0000099-sessions-match-by-session-id
**Version:** 0.27.2
**Status:** active

## Active Skills

None.

## Functional Requirements Directory

| File | Requirement |
|------|------------|
| [req-001-match-by-session-id.md](requirements/req-001-match-by-session-id.md) | Reconcile matches a running entry by session id |
| [req-002-remove-by-repo-path.md](requirements/req-002-remove-by-repo-path.md) | The registry removes entries by repo path |
| [req-003-install-drops-hub-entry.md](requirements/req-003-install-drops-hub-entry.md) | `ccl install` drops the hub entry |

## Non-Functional Requirements

| ID | Category | Requirement | Target | Measurement |
|----|----------|------------|--------|-------------|
| NFR-001 | Quality | Package coverage stays above the module gate | At least 80% | `scripts/coverage-gate.sh 80` |

## Component Interactions

```mermaid
flowchart LR
    C[cli] -->|Installer.Registry| I[install]
    I -->|RemoveByRepoPath| R[registry]
    R -->|ps -t tty| P[ProcessLister]
```

## Test impact

| Cause | Test | Unit |
|-------|------|------|
| Backlog entry id 0000097 | none found | u1 |
| New test file | none found | u1 |

## Branch-point reads

| File | Commit read | Unit |
|------|-------------|------|
| `src/registry/reconcile.go` | 2b95a60 | u1 |
| `src/registry/reconcile_test.go` | 2b95a60 | u1 |
| `src/registry/registry.go` | 2b95a60 | u2 |
| `src/registry/registry_test.go` | ee22f29 | u2 |
| `src/install/install.go` | ee22f29 | u3 |
| `src/install/install_test.go` | ee22f29 | u3 |
| `src/cli/install.go` | 51aa13a | u3 |
| `docs/user-guide.md` | b791388 | u4 |
| `src/registry/component.yml` | 9ce8dce | u4 |
| `src/registry/docs/interface-contract.md` | 2b95a60 | u4 |
| `src/registry/docs/test-coverage.md` | 6d42d35 | u4 |
| `src/install/component.yml` | ee22f29 | u4 |
| `src/install/docs/interface-contract.md` | 51aa13a | u4 |
| `src/install/docs/dependencies.md` | ee22f29 | u4 |

## Concurrency plan

| Unit | Depends on | Writes | Batch | Sequential reason | Shared resources |
|------|-----------|--------|-------|-------------------|------------------|
| u1 | none | `src/registry/reconcile.go`, `src/registry/reconcile_test.go` | 1 | it shares the `registry` package build | none |
| u2 | u1 | `src/registry/registry.go`, `src/registry/registry_test.go` | 2 | it shares the `registry` package build | none |
| u3 | u2 | `src/install/install.go`, `src/install/install_test.go`, `src/cli/install.go` | 3 | it calls the new registry function | none |
| u4 | u1, u2, u3 | `docs/user-guide.md`, `src/registry/component.yml`, `src/registry/docs/interface-contract.md`, `src/registry/docs/test-coverage.md`, `src/install/component.yml`, `src/install/docs/interface-contract.md`, `src/install/docs/dependencies.md` | 4 | it describes the finished behaviour | none |

## Assumptions

| ID | Assumption | Impact if Wrong |
|----|-----------|----------------|
| A-001 | Claude Code keeps the session id in the command line of the running process | A live session reads `exited` |

## Open Questions

None.
