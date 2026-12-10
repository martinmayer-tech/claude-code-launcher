# Execution Plan - Project rows show the git branch

**Feature:** 0000119-project-rows-show-the-git-branch
**Version:** 0.33.0
**Status:** active

## Active Skills

None.

## Functional Requirements Directory

| File | Requirement |
|------|------------|
| [req-001-git-states-and-list-column.md](requirements/req-001-git-states-and-list-column.md) | The `git` read, the parser, the backend method, and the list column |
| [req-002-branch-on-project-rows.md](requirements/req-002-branch-on-project-rows.md) | The branch on each TUI row and the 10-second read |

## Non-Functional Requirements

| ID | Category | Requirement | Target | Measurement |
|----|----------|------------|--------|-------------|
| NFR-001 | Quality | Coverage stays above the module gate | At least 80% | `scripts/coverage-gate.sh 80` |
| NFR-002 | Performance | One `git` read ends in time | 2 s | A context timeout in `cli` |

## Component Interactions

```mermaid
flowchart LR
    T[tui] -->|GitStates| C[cli]
    C -->|git status| G[git]
```

## Units

| Unit | Work | Requirement |
|------|------|-------------|
| u1-cli-git-states | The read, the parser, the interface method, the column, and tests | REQ-001 |
| u2-tui-branch-rows | The timer, the row, and tests | REQ-002 |
| u3-living-docs | Component manifests, component docs, the user guide, and the architecture records | all |

## Test impact

| Cause | Test | Unit |
|-------|------|------|
| Backlog entry id 0000115 | none found | u1 |
| New list column | `src/cli/project_test.go`, `src/cli/remote_test.go` | u1 |
| New `Backend` method | `fakeBackend` in `src/tui/model_test.go` | u1 |
| New test file | none found | u1 |

## Branch-point reads

| File | Commit read | Unit |
|------|-------------|------|
| `src/cli/project.go` | 0f5ed06 | u1 |
| `src/cli/project_git.go` | new | u1 |
| `src/cli/help.go` | 0f5ed06 | u1 |
| `src/cli/project_test.go` | 5357d66 | u1 |
| `src/cli/remote_test.go` | ee22f29 | u1 |
| `src/tui/backend.go` | 0f5ed06 | u1 |
| `src/tui/model_test.go` | 0f5ed06 | u1 |
| `src/tui/model.go` | 0f5ed06 | u2 |
| `src/tui/layout.go` | f120731 | u2 |
| `docs/user-guide.md` | 0f5ed06 | u3 |
| `src/cli/component.yml` | 0f5ed06 | u3 |
| `src/tui/component.yml` | 0f5ed06 | u3 |

## Concurrency plan

| Unit | Depends on | Writes | Batch | Sequential reason | Shared resources |
|------|-----------|--------|-------|-------------------|------------------|
| u1 | none | `src/cli/project.go`, `src/cli/project_git.go`, `src/cli/project_git_test.go`, `src/cli/help.go`, `src/tui/backend.go`, `src/tui/model_test.go` | 1 | u2 uses the type that u1 adds | none |
| u2 | u1 | `src/tui/model.go`, `src/tui/layout.go`, `src/tui/branch_test.go` | 2 | it needs the interface method | none |
| u3 | u1, u2 | `docs/user-guide.md`, the `component.yml` of `cli` and `tui`, and the docs of those components | 3 | it describes the finished behaviour | none |

## Assumptions

| ID | Assumption | Impact if Wrong |
|----|-----------|----------------|
| A-001 | `git` sits on the `PATH` | Every row shows no branch |

## Open Questions

None.
