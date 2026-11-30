---
title: "Feature Brief - Project actions and two panes in the TUI"
summary: "The TUI shows a project list beside the selected project and acts on a project with one key."
status: "approved"
version: "0.1.0"
---
# Feature Brief - Project actions and two panes in the TUI

**Feature ID:** 0000078-tui-project-actions

## Business Goal

The TUI lists projects and sessions, but only `o` and `r` act on a project. To add, remove, rename, or set Remote Control on a project, the human leaves the TUI and runs `ccl project`. With 15 projects the list has no filter and the screen shows no detail for the selected project. The step makes the TUI the place to select a project and act on it.

## Features

| Feature | User Stories | Priority | Wave |
|---------|-------------|----------|------|
| Two-pane layout | As a launcher user, I see the project list beside the selected project's folder, setting, and sessions, so that I read a project without opening it. | must-have | 1 |
| Project keys | As a launcher user, I add, remove, rename, and set Remote Control on a project with one key each, so that I never leave the TUI. | must-have | 1 |
| Rename command | As a launcher user, I run `ccl project rename {old} {new}`, so that the CLI matches the TUI. | must-have | 1 |
| Filter and help | As a launcher user, I filter the project list by name and read every key in a help view, so that a long list and many keys stay usable. | must-have | 1 |
| Mouse | As a launcher user, I click a row to select it and scroll with the wheel, so that I can use the TUI without the keyboard. | should-have | 1 |

## Waves

| Wave | Features Included | Ships When |
|------|-------------------|------------|
| 1 | All five features | The model tests pass, the docs match, the images show each new state, and CI is green |

## Target Architecture

### Components

| Component | Type | New or Existing | Responsibility |
|-----------|------|-----------------|---------------|
| tui | component-pack | existing | Two panes, project keys, prompts, a confirmation, the filter, the help view, and mouse input. It adds four calls to `Backend`. |
| projects | component-pack | existing | `Store.Rename` renames a project folder in place. |
| cli | component-pack | existing | `ccl project rename {old} {new}`. `tuiBackend` implements the four new calls. |

### Data Ownership

| Data Store | Owner Component | Shared With |
|------------|----------------|-------------|
| `projects/{name}/` | projects | cli (through the store), tui (through the backend) |

### Integration Points

| From | To | Method | Contract |
|------|-----|--------|----------|
| tui | cli | Go interface | `Backend` gains `AddProject`, `RemoveProject`, `RenameProject`, and `SetRemoteControl`. |
| cli | projects | Go call | `Store.Add`, `Store.Remove`, `Store.Rename`, `Store.SetRemoteControl`, and `CheckTrusted`. |

## Stack

| Concern | Decision |
|---------|----------|
| Language | Go 1.27 |
| Runtime | none |
| Framework | Bubble Tea v2 |
| Frontend | none |
| Database | none |
| ORM | none |
| Testing | `go test` |
| IaC | none |
| Cloud | none |
| Compute | none |
| CI | GitHub Actions |
| Build target | local |

## Scope Boundaries

### In Scope
- The two-pane layout, which stacks below 80 columns.
- The keys `enter`, `o`, `r`, `a`, `d`, `e`, `t`, `/`, and `?` on the project pane.
- Path and name prompts built on a small text field of the `tui` component.
- `Store.Rename` and `ccl project rename`.
- Mouse click and wheel support.
- A status-line result for each action.
- `freeze` images of the new states.

### Out of Scope
- A character for each project (step 3).
- Colour changes (step 4).
- A confirmation before rename or Remote Control toggle.
- Closing sessions when the human removes a project.

### Deferred
- Nothing deferred.

## Non-Functional Requirements

| NFR | Target | Measurement |
|-----|--------|-------------|
| Test coverage of the new keys | One model test for each key, the filter, and the help view | `go test ./src/tui` with a fake backend |

## Constraints and Assumptions

### Constraints
- `tui` imports no other component of the repo.
- No package `init` queries the terminal.
- Removing a project leaves its sessions running, and the confirmation says so.

### Assumptions
- Nobody else uses `ccl`, so the changed footer needs no alias or migration.

## Scenario Paths

**Happy path:** The human opens `ccl`. The left pane lists projects with a session count. The right pane shows the selected project's folder, setting, and sessions. The human presses `a`, types a path, accepts the filled name, and the project appears.

> Each key calls one backend method. The status line reports the result and the list reloads.

**First-run path:** With no project, the left pane says so and the right pane stays empty. `a` starts the add prompt.

> `a`, `/`, `?`, and `q` work with no project.

**Error / sad path:** A missing folder, an untrusted folder, a bad name, or a taken name shows `error:` in the status line. Nothing changes.

> The backend returns the error from the `projects` component and the TUI shows it.

**Cross-session continuity:** Each key writes through the `projects` store once. Quitting during a prompt writes nothing. The next refresh reloads the list.

> The TUI holds no data beyond the last lists.

## Acceptance Criteria

- [ ] A model test covers each project key (`enter`, `o`, `r`, `a`, `d`, `e`, `t`), the filter, and the help view with a fake backend.
- [ ] The left pane lists projects with a session count. The right pane shows the folder, the Remote Control setting, and the sessions of the selected project.
- [ ] Below 80 columns, the panes stack.
- [ ] `d` removes the project after `y` and the confirmation says the sessions keep running.
- [ ] `ccl project rename {old} {new}` renames the project folder in place, and `Store.Rename` has tests.
- [ ] `/` filters as the human types, `esc` clears it, and `?` shows every key. The footer shows the keys of the focused pane only.
- [ ] A click selects a row and focuses its pane. The wheel scrolls.
- [ ] `freeze` images at 100 by 30 cells show the two-pane layout, a prompt, a confirmation, and the filter.
