# Execution Plan - Project names from the path

**Feature:** 0000090-project-names-from-path
**Version:** 0.27.0
**Status:** active

## Active Skills

None.

## Functional Requirements Directory

| File | Requirement |
|------|------------|
| [req-001-projects-folder-setting.md](requirements/req-001-projects-folder-setting.md) | Read and set the projects folder |
| [req-002-default-name.md](requirements/req-002-default-name.md) | Name a nested folder after its path |
| [req-003-tui-prompt.md](requirements/req-003-tui-prompt.md) | The TUI prompt offers the same name |

## Non-Functional Requirements

| ID | Category | Requirement | Target | Measurement |
|----|----------|------------|--------|-------------|
| NFR-001 | Security | The `root` file is private to the user | Mode 600 | A store test |

## Data Model Summary

| Entity | Owner Component | Key Fields | Relationships |
|--------|----------------|------------|--------------|
| `root` file | projects | One absolute folder path | Sits beside the `motion` file |

## Component Interactions

```mermaid
flowchart LR
    T[tui] -->|DefaultName| C[cli]
    C -->|Store.Root, DefaultName| P[projects]
```

## Test impact

| Cause | Test | Unit |
|-------|------|------|
| Backlog entry id 0000086 | none found | u1 |
| New test file | none found | u1 |
| Changed `defaultName` in `tui` | `src/tui/projects_test.go` | u3 |

## Branch-point reads

| File | Commit read | Unit |
|------|-------------|------|
| `src/projects/store.go` | 5d9433f | u1 |
| `src/projects/root.go` | new | u1 |
| `src/projects/root_test.go` | new | u1 |
| `src/cli/project.go` | 5d9433f | u2 |
| `src/cli/help.go` | 5d9433f | u2 |
| `src/cli/project_root_test.go` | new | u2 |
| `src/tui/backend.go` | 5d9433f | u3 |
| `src/tui/prompt.go` | 5d9433f | u3 |
| `src/tui/model_test.go` | f3aed55 | u3 |
| `src/tui/projects_test.go` | 5d9433f | u3 |
| `src/cli/tui_backend.go` | 5d9433f | u3 |
| `docs/user-guide.md` | 5e516e6 | u4 |
| `docs/architecture-overview.md` | 5e516e6 | u4 |
| `docs/decisions-index.md` | 5e516e6 | u4 |
| `src/projects/component.yml` | 5d9433f | u4 |
| `src/cli/component.yml` | 5e516e6 | u4 |
| `src/tui/component.yml` | f3aed55 | u4 |
| `src/projects/docs/data-contract.md` | 47d0003 | u4 |
| `src/projects/docs/interface-contract.md` | 5d9433f | u4 |
| `src/cli/docs/interface-contract.md` | 5e516e6 | u4 |
| `src/tui/docs/interface-contract.md` | f3aed55 | u4 |
| `src/projects/docs/test-coverage.md` | 5d9433f | u4 |
| `src/cli/docs/test-coverage.md` | 5e516e6 | u4 |
| `src/tui/docs/test-coverage.md` | f3aed55 | u4 |

## Concurrency plan

| Unit | Depends on | Writes | Batch | Sequential reason | Shared resources |
|------|-----------|--------|-------|-------------------|------------------|
| u1 | none | `src/projects/store.go`, `src/projects/root.go`, `src/projects/root_test.go` | 1 | the other units call its API | none |
| u2 | u1 | `src/cli/project.go`, `src/cli/help.go`, `src/cli/project_root_test.go` | 2 | the TUI backend calls its name function | none |
| u3 | u2 | `src/tui/backend.go`, `src/tui/prompt.go`, `src/tui/model_test.go`, `src/tui/projects_test.go`, `src/cli/tui_backend.go` | 3 | it shares the `cli` package with u2 | none |
| u4 | u1, u2, u3 | `docs/user-guide.md`, `docs/architecture-overview.md`, `docs/decisions-index.md`, the three `component.yml` files, and the component docs | 4 | it describes the finished behaviour | none |

## Assumptions

| ID | Assumption | Impact if Wrong |
|----|-----------|----------------|
| A-001 | Two folders that give one name are rare | The second add fails until the user passes `--name` |
| A-002 | The typed path matches the case on disk | The project takes the folder name |

## Open Questions

None.
