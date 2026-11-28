---
title: "Feature Brief - TUI to control sessions"
summary: "Adds a terminal UI that lists projects and sessions and opens, resumes, and closes them."
status: "approved"
version: "0.1.0"
---
# Feature Brief - TUI to control sessions

**Feature ID:** 0000052-session-tui

> Built from backlog entry 0000044 by initiative 0000041 step 4. The initiative chart approved the design inputs.

## Business Goal

The hub runs as an empty Claude Code session in its own Terminal window, and the human finds it confusing. The human wants local control only. A TUI that `ccl` opens with no arguments gives that control in one clear screen.

## Features

| Feature | User Stories | Priority | Wave |
|---------|-------------|----------|------|
| Project and session lists | As a launcher user, I see my projects and open sessions with their status, so that I know what runs. | must-have | 1 |
| Open and resume | As a launcher user, I open a session for a project or resume a past one, so that I start work without typing a command. | must-have | 1 |
| Close | As a launcher user, I close a session, so that I stop work from the same screen. | must-have | 1 |
| Snapshot and restore | As a launcher user, I snapshot and restore sessions from the screen, so that I survive a restart. | should-have | 1 |
| Remote Control column | As a launcher user, I see each project's Remote Control setting, so that I know how a session starts. | should-have | 1 |
| Start from `ccl` | As a launcher user, I run `ccl` or `ccl tui` to open the screen, so that I need no new habit. | must-have | 1 |
| Licence file | As a maintainer, I read each linked module and its licence in one file, so that I meet the licence notice terms. | must-have | 1 |

## Waves

One wave. The feature has seven rows that share one component.

## Target Architecture

### Components

| Component | Type | New or Existing | Responsibility |
|-----------|------|-----------------|---------------|
| tui | component-pack | new | The Bubble Tea model, its keys, and its views. It owns no data. |
| cli | component-pack | existing | Starts the TUI and wires the real backend to the existing packages. |

### Data Ownership

| Data Store | Owner Component | Shared With |
|------------|----------------|-------------|
| Project config | projects | tui reads through the cli backend |
| `sessions.json` | registry | tui reads through the cli backend |
| Snapshot state | lifecycle | tui calls snapshot and restore through the cli backend |

### Integration Points

| From | To | Method | Contract |
|------|-----|--------|----------|
| cli | tui | Go call | `tui.Run(backend, in, out)` starts the program with a `Backend`. |
| cli backend | projects, registry, sessions, resume, lifecycle | Go call | The packages the commands already call. |

## Stack

| Concern | Decision |
|---------|----------|
| Language | Go 1.27 |
| Runtime | go |
| Framework | `github.com/charmbracelet/bubbletea` v1.3.10 |
| Frontend | none |
| Database | none |
| ORM | none |
| Testing | go-test |
| IaC | none |
| Cloud | none |
| Compute | none |
| CI | GitHub Actions |
| Build target | local |

## Scope Boundaries

### In Scope
- A `tui` component with a model, keys, and views.
- `ccl` with no arguments, and `ccl tui`, start it. `ccl --help` still prints help.
- A refresh of the session list every 2 seconds.
- A third-party licence file for each linked module.

### Out of Scope
- Animated characters. Step 7 adds them.
- Changing the Remote Control setting from the TUI. The column only shows it.
- Removing the hub. Step 5 does that.

### Deferred
- Hub handling in the TUI waits for step 5.

## Non-Functional Requirements

| NFR | Target | Measurement |
|-----|--------|-------------|
| Test coverage | 80% of statements, as the CI gate sets | `go tool cover` in CI |
| Refresh | The list refreshes every 2 seconds | A model test sends the tick message |

## Constraints and Assumptions

### Constraints
- The three charmbracelet modules are the only new direct dependencies.
- The TUI holds no data and writes no file.

### Assumptions
- Standard output is a terminal when the human runs `ccl` with no arguments. If it isn't, `ccl` prints help.

## Scenario Paths

**Happy path:** The human runs `ccl`. The screen lists projects and sessions. The human selects a project and presses open. A Terminal window opens and the session shows as running.

> The TUI lists, opens, resumes, and closes sessions through the backend.

**First-run path:** No project exists and no session runs. The screen says so and names `ccl project add`.

> Both lists show an empty-state line.

**Error / sad path:** A backend call fails. The screen shows the error in a status line and stays open.

> No error closes the program.

**Cross-session continuity:** The TUI holds no state. A closed TUI leaves every session running. A new TUI reads the registry again.

> Nothing is at risk on interruption.

## Acceptance Criteria

- [ ] A test drives the TUI model with key events and fakes, and the fake backend receives the matching open and close calls.
- [ ] `ccl` with no arguments opens the TUI, and `ccl --help` still prints help.
- [ ] A test shows the session list refreshes on a 2-second tick.
- [ ] The licence file lists each linked module and its licence.
