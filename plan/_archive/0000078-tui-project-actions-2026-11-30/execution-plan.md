# Execution Plan - Project actions and two panes in the TUI

> Every requirement traces to a user story or acceptance criterion.

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000078-tui-project-actions
**Version:** 0.22.0
**Status:** active

## Active Skills

| Skill | Scope | Purpose |
|-------|-------|---------|
| none | plan | No capability skill applies. |

## Functional Requirements Directory

| File | Requirement |
|------|------------|
| [req-001-two-pane-layout.md](requirements/req-001-two-pane-layout.md) | The left pane lists projects and the right pane shows the selected one. |
| [req-002-add-a-project.md](requirements/req-002-add-a-project.md) | `a` adds a project from a path prompt and a name prompt. |
| [req-003-remove-a-project.md](requirements/req-003-remove-a-project.md) | `d` removes a project after `y`. |
| [req-004-rename-and-remote-control-keys.md](requirements/req-004-rename-and-remote-control-keys.md) | `e` renames, `t` toggles Remote Control, and `enter`, `o`, and `r` keep their actions. |
| [req-005-rename-command.md](requirements/req-005-rename-command.md) | `Store.Rename` and `ccl project rename`. |
| [req-006-filter-the-project-list.md](requirements/req-006-filter-the-project-list.md) | `/` filters the list by name. |
| [req-007-help-view-and-footer.md](requirements/req-007-help-view-and-footer.md) | `?` shows every key and the footer shows the focused pane's keys. |
| [req-008-mouse.md](requirements/req-008-mouse.md) | A click selects a row and the wheel scrolls. |

## Non-Functional Requirements

| ID | Category | Requirement | Target | Measurement |
|----|----------|------------|--------|-------------|
| NFR-001 | Quality | Each new key, the filter, and the help view have a model test | 1 test or more for each | `go test ./src/tui` with a fake backend |
| NFR-002 | Quality | Coverage holds | At least 80% of statements across the repo | `scripts/coverage-gate.sh 80` |
| NFR-003 | Behaviour | No package `init` queries the terminal | 0 queries | `src/tui/modules_test.go` and a grep for `HasDarkBackground` |

## API Summary

The feature adds no HTTP API. It adds one command and four `Backend` calls.

| Interface | Description | Feature |
|-----------|-------------|---------|
| `ccl project rename {old} {new}` | Renames a project folder in place. | REQ-005 |
| `Backend.AddProject(path, name)` | Checks trust and saves the project. | REQ-002 |
| `Backend.RemoveProject(name)` | Removes the project entry and leaves sessions running. | REQ-003 |
| `Backend.RenameProject(old, new)` | Renames the project. | REQ-004 |
| `Backend.SetRemoteControl(name, on)` | Writes the project setting. | REQ-004 |

## Data Model Summary

The feature changes no data format. `projects` still owns `projects/{name}/`. Rename moves the folder.

| Entity | Owner Component | Key Fields | Relationships |
|--------|----------------|------------|--------------|
| project folder | projects | `path`, `remote-control` | none |

## Component Interactions

```mermaid
flowchart LR
    TUI[tui] -->|Backend calls| CLI[cli tuiBackend]
    CLI -->|Add, Remove, Rename, SetRemoteControl, CheckTrusted| Proj[projects]
    CLI -->|Open, Close| Sess[sessions]
```

## ADR decisions

No ADR applies. The step adds no library, changes no data ownership, and keeps the stack. The new `Backend` calls follow the existing pattern.

## Test impact

| Cause | Test | Unit |
|-------|------|------|
| Backlog entry id 0000073 | none found | U-tui |
| New footer | `src/tui/model_test.go` `TestWindowSizeAndHelp` and `TestReq001UpdateKeyAppearsInTheFooter` read the footer. The update key moves to the help view. | U-tui |
| New layout | `src/tui/model_test.go` and `src/tui/characters_test.go` read the old stacked boxes and `Projects` and `Sessions` headings | U-tui |
| New `Backend` calls | Every fake backend in `src/tui/model_test.go` needs the four methods | U-tui |
| Capture states | `src/tui/capture_test.go` `captureStates` gains the new states | U-tui |
| Usage line and help pages | `src/cli/help_test.go` and `src/cli/project_test.go` read the `project` usage | U-cli |
| Doc trace tests | `src/cli/docs_repos_removed_test.go` scans living docs for repo traces | U-docs |
| Skill count, skill-text budget, size cap, workflow edit | none found | none |

## Branch-point reads

| File | Commit read | Unit |
|------|-------------|------|
| src/projects/store.go | 47d0003 | U-store |
| src/projects/store_test.go | da64665 | U-store |
| src/tui/backend.go | 2b95a60 | U-tui |
| src/tui/model.go | 2b95a60 | U-tui |
| src/tui/view.go | 2b95a60 | U-tui |
| src/tui/keys.go | 2b95a60 | U-tui |
| src/tui/model_test.go | 2b95a60 | U-tui |
| src/tui/capture_test.go | 2b95a60 | U-tui |
| src/cli/project.go | 037a4e7 | U-cli |
| src/cli/project_test.go | 037a4e7 | U-cli |
| src/cli/help.go | 037a4e7 | U-cli |
| src/cli/help_test.go | 037a4e7 | U-cli |
| src/cli/tui_backend.go | 2b95a60 | U-cli |
| src/cli/tui_test.go | 2b95a60 | U-cli |
| src/tui/component.yml | new read at U-docs | U-docs |
| docs/user-guide.md | 2b95a60 | U-docs |

## Concurrency plan

| Unit | Depends on | Writes | Batch | Sequential reason | Shared resources |
|------|-----------|--------|-------|-------------------|------------------|
| U-store | none | `src/projects/store.go`, `src/projects/store_test.go` | 1 | none | none |
| U-tui | none | `src/tui/*.go` | 1 | none | none |
| U-cli | U-store, U-tui | `src/cli/project.go`, `src/cli/project_test.go`, `src/cli/help.go`, `src/cli/help_test.go`, `src/cli/tui_backend.go`, `src/cli/tui_test.go` | 2 | Implements the `Backend` calls and the store call that batch 1 writes | none |
| U-docs | U-cli | `src/*/docs/*`, `src/*/component.yml`, `docs/user-guide.md`, `plan/changelog/*` | 3 | Describes the finished code | none |
| U-images | U-cli | `plan/current/screenshots/*` | 3 | Renders the finished screens | none |

## Assumptions

| ID | Assumption | Impact if Wrong |
|----|-----------|----------------|
| A-001 | Nobody else uses the footer or the `ccl project` usage line | A script that parses them breaks |
| A-002 | A session matches its project by folder path | A session of a symlinked path shows under `Other sessions` |

## Open Questions

None.
