# Execution Plan - Project names from the path

> Every requirement traces to a user story or acceptance criterion.

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000090-project-names-from-path
**Version:** 0.26.0
**Status:** active

## Active Skills

| Skill | Scope | Purpose |
|-------|-------|---------|
| none | plan | No capability skill applies. |

## Functional Requirements Directory

| File | Requirement |
|------|------------|
| [req-001-projects-folder-setting.md](requirements/req-001-projects-folder-setting.md) | `ccl project root` shows or sets the projects folder. |
| [req-002-default-name-from-the-path.md](requirements/req-002-default-name-from-the-path.md) | `ccl project add` builds the default name from the path. |
| [req-003-same-default-in-the-tui.md](requirements/req-003-same-default-in-the-tui.md) | The TUI add prompt offers the same default. |

## Non-Functional Requirements

| ID | Category | Requirement | Target | Measurement |
|----|----------|------------|--------|-------------|
| NFR-001 | Performance | Help stays fast | `ccl --help` under 0.5 s | timed run |
| NFR-002 | Quality | Coverage holds | At least 80% of statements | `scripts/coverage-gate.sh 80` |

## API Summary

| Interface | Description | Feature |
|-----------|-------------|---------|
| `ccl project root [path]` | Prints or sets the projects folder | REQ-001 |
| `Store.Root(home)`, `Store.SetRoot(path)` | Read and write the `root` file | REQ-001 |
| `projects.DefaultName(root, folder)` | Builds the default name | REQ-002 |
| `Backend.DefaultName(path)` | Returns the name the prompt offers | REQ-003 |

## Data Model Summary

| Entity | Owner Component | Key Fields | Relationships |
|--------|----------------|------------|--------------|
| `root` file | projects | one absolute path | none |

## Component Interactions

```mermaid
flowchart LR
    TUI[tui] -->|Backend.DefaultName| CLI[cli]
    CLI -->|Root, SetRoot, DefaultName| Proj[projects]
```

## ADR decisions

[ADR-0000036](../../docs/adr/0036-keep-the-projects-folder-in-a-root-file.md) records the data ownership of the `root` file.

## Test impact

| Cause | Test | Unit |
|-------|------|------|
| Backlog entry id 0000086 | none found | none |
| New `Backend` call | `src/tui/model_test.go` fake backend needs `DefaultName` | U-tui |
| Removed `defaultName` function | `src/tui/projects_test.go` `TestReq002DefaultNameFollowsTheFolder` | U-tui |
| Usage line and help pages | `src/cli/help_test.go` reads the `project` pages | U-cli |
| New test file | none found for repo style tests | U-projects, U-cli |
| Skill count, skill-text budget, size cap, workflow edit | none found | none |

## Branch-point reads

| File | Commit read | Unit |
|------|-------------|------|
| src/projects/store.go | 5d9433f | U-projects |
| src/projects/root.go | new | U-projects |
| src/cli/project.go | 5d9433f | U-cli |
| src/cli/help.go | 5d9433f | U-cli |
| src/cli/tui_backend.go | 5d9433f | U-cli |
| src/tui/backend.go | 5d9433f | U-tui |
| src/tui/prompt.go | 5d9433f | U-tui |
| src/tui/model_test.go | f3aed55 | U-tui |
| src/tui/projects_test.go | 5d9433f | U-tui |
| src/projects/component.yml | 5d9433f | U-docs |
| src/cli/component.yml | f3aed55 | U-docs |
| src/tui/component.yml | f3aed55 | U-docs |
| docs/user-guide.md | f3aed55 | U-docs |
| docs/architecture-overview.md | f3aed55 | U-docs |
| docs/component-registry.md | f3aed55 | U-docs |
| docs/decisions-index.md | 5d9433f | U-docs |

## Concurrency plan

| Unit | Depends on | Writes | Batch | Sequential reason | Shared resources |
|------|-----------|--------|-------|-------------------|------------------|
| U-projects | none | `src/projects/root.go`, `src/projects/root_test.go`, `src/projects/store.go` | 1 | The other units call its API | none |
| U-cli | U-projects | `src/cli/project.go`, `src/cli/project_root_test.go`, `src/cli/help.go`, `src/cli/tui_backend.go` | 2 | Adds the backend method before the interface requires it | none |
| U-tui | U-cli | `src/tui/backend.go`, `src/tui/prompt.go`, `src/tui/model_test.go`, `src/tui/projects_test.go` | 3 | The new interface call breaks the build until U-cli lands | none |
| U-docs | U-tui | `src/*/docs/*`, `src/*/component.yml`, `docs/user-guide.md`, `docs/architecture-overview.md`, `docs/component-registry.md`, `docs/decisions-index.md`, `plan/changelog/*` | 4 | Describes the finished code | none |

## Assumptions

| ID | Assumption | Impact if Wrong |
|----|-----------|----------------|
| A-001 | The path case of the projects folder matches the case of the added folder | A differently cased path gets the folder name only |

## Open Questions

None.
