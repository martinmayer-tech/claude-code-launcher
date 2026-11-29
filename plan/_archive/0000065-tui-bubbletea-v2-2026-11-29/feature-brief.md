---
title: "Feature Brief - TUI on Bubble Tea v2 with no start-up delay"
summary: "Moves the TUI to Bubble Tea v2 so that no ccl command waits on a terminal colour query."
status: "approved"
version: "0.1.0"
---
# Feature Brief - TUI on Bubble Tea v2 with no start-up delay

**Feature ID:** 0000065-tui-bubbletea-v2

## Business Goal

Package `init` in `bubbletea` v1 queries the terminal colour. A terminal that doesn't answer delays every `ccl` command by 5 seconds. A timing run on 2026-11-29 measured 5.02 seconds for both `ccl --help` and `ccl project list`. The TUI moves to Bubble Tea v2, which removes the query from start-up.

## Features

| Feature | User Stories | Priority | Wave |
|---------|-------------|----------|------|
| No start-up query | US-001: As a launcher user, I run any `ccl` command in a terminal that doesn't answer colour queries, so that the command starts at once. | must-have | 1 |
| Same TUI look | US-002: As a launcher user, I see the same layout in the TUI after the upgrade, so that nothing changes by surprise. | must-have | 1 |
| Image evidence | US-003: As a reviewer, I compare images of each TUI state before and after the change, so that I check the layout. | should-have | 1 |

## Waves

One wave.

| Wave | Features Included | Ships When |
|------|-------------------|------------|
| 1 | All three features | CI is green and the timing criterion holds |

## Target Architecture

### Components

| Component | Type | New or Existing | Responsibility |
|-----------|------|-----------------|---------------|
| tui | component-pack | existing | The model, keys, and views on Bubble Tea v2 |
| cli | component-pack | existing | Starts the TUI. Starts `ccl-tui` if v2 still queries the terminal. |
| install | component-pack | existing | Places and signs `ccl-tui` only in the fallback |

### Data Ownership

| Data Store | Owner Component | Shared With |
|------------|----------------|-------------|
| none | none | none |

### Integration Points

| From | To | Method | Contract |
|------|-----|--------|----------|
| cli | tui | Go call, `tui.Run` | unchanged |

## Stack

| Concern | Decision |
|---------|----------|
| Language | Go 1.27 |
| Runtime | go |
| Framework | `charm.land/bubbletea/v2`, `charm.land/lipgloss/v2`, `charm.land/bubbles/v2` |
| Frontend | none |
| Database | none |
| ORM | none |
| Testing | go test |
| IaC | none |
| Cloud | none |
| Compute | none |
| CI | GitHub Actions |
| Build target | local |

## Scope Boundaries

### In Scope
- Replace the three v1 modules with their v2 versions and port the model, views, keys, and tests.
- Time `ccl --help` and `ccl project list` in a silent pseudo terminal.
- Capture each TUI state as an image before and after the change.
- Fall back to a second binary `ccl-tui` only if v2 still queries the terminal.

### Out of Scope
- Piyo, the update key, and the waiting state. Step 3 owns them.
- A change to the TUI layout or keys.

### Deferred
- None.

## Non-Functional Requirements

| NFR | Target | Measurement |
|-----|--------|-------------|
| Latency | `ccl --help` finishes in under 0.5 seconds in a silent pseudo terminal | A Python `pty` timing run, baseline 5.02 seconds |
| Coverage | At least 80% | `scripts/coverage-gate.sh 80` in CI |

## Constraints and Assumptions

### Constraints
- Every assertion in the model tests stays. The port changes the API calls only.
- Nobody else uses `ccl` yet, so the step adds no alias or migration.

### Assumptions
- The `charm.land` modules resolve through the Go module proxy.
- v2 reads the terminal colour only when a program starts, not in package `init`.

## Scenario Paths

**Happy path:** The human runs `ccl --help` in a terminal that doesn't answer colour queries. The page prints in under 0.5 seconds.

> `ccl --help` prints at once, with no wait on the terminal.

**First-run path:** With no projects or sessions, the TUI shows the same empty-state text and layout as before.

> The empty TUI looks the same as before.

**Error / sad path:** If v2 still queries the terminal at start-up, the step builds `ccl-tui` and `ccl tui` starts it.

> The fallback keeps the other commands fast.

**Cross-session continuity:** The step changes no stored data. A session list that exists before the upgrade shows after it.

> The upgrade leaves the registry alone.

## Acceptance Criteria

- [ ] `ccl --help` finishes in under 0.5 seconds in a silent pseudo terminal.
- [ ] The TUI images before and after v2 show the same layout.
- [ ] Every model test assertion passes on the v2 API.
