---
title: "Feature Brief - Launcher cleanup and doctor auth detail"
summary: "Removes launcher scripts of ended sessions, and makes the claude-auth doctor detail readable."
status: "approved"
version: "0.1.0"
---
# Feature Brief - Launcher cleanup and doctor auth detail

**Feature ID:** 0000054-launcher-cleanup

## Business Goal

The launcher folder keeps one shell script for each session that `ccl` ever opened. On 2026-11-27 it held four scripts while one session was open. The `ccl doctor` line `ok   claude-auth: {` shows the first line of JSON, which tells the reader nothing. This step removes stale launchers and prints a readable auth detail. Source: backlog entry 0000047.

## Features

| Feature | User Stories | Priority | Wave |
|---------|-------------|----------|------|
| Launcher cleanup | As a ccl user, I run `ccl list` or `ccl close`, so that the launcher scripts of ended sessions disappear and the folder holds only live ones. | must-have | 1 |
| Auth detail | As a ccl user, I run `ccl doctor`, so that the `claude-auth` line reads `logged in with claude.ai`. | must-have | 1 |

## Waves

| Wave | Features Included | Ships When |
|------|-------------------|------------|
| 1 | Launcher cleanup, auth detail | Both criteria pass in CI |

## Target Architecture

### Components

| Component | Type | New or Existing | Responsibility |
|-----------|------|-----------------|---------------|
| terminal | component-pack | existing | Owns launcher scripts. Gains a prune function. |
| sessions | component-pack | existing | Chooses which launchers to keep, from the reconciled sessions. |
| cli | component-pack | existing | Calls the prune from `ccl list` and `ccl close`. Parses the auth JSON in `ccl doctor`. |

### Data Ownership

| Data Store | Owner Component | Shared With |
|------------|----------------|-------------|
| `launchers/` folder | terminal | none |
| `sessions.json` | registry | cli, sessions (read only) |

### Integration Points

| From | To | Method | Contract |
|------|-----|--------|----------|
| cli | terminal | Go call | `PruneLaunchers(dir, keep, olderThan)` |
| cli | registry | Go call | `Reconcile()` (unchanged) |

## Stack

| Concern | Decision |
|---------|----------|
| Language | Go |
| Runtime | Go |
| Framework | none |
| Frontend | none |
| Database | none |
| ORM | none |
| Testing | go test |
| IaC | none |
| Cloud | none |
| Compute | local |
| CI | GitHub Actions |
| Build target | local |

## Scope Boundaries

### In Scope
- Remove the launcher of a session that has ended, from `ccl list` and `ccl close`.
- Keep the launcher of a running session.
- Print a readable `claude-auth` detail from the JSON of `claude auth status`.

### Out of Scope
- A registry field that records the launcher path.
- Any change to `ccl open` or `ccl resume`.

### Deferred
- A launcher cleanup that runs on a timer. It blocks nothing.

## Non-Functional Requirements

| NFR | Target | Measurement |
|-----|--------|-------------|
| Safety | A launcher younger than one minute is never removed | Unit test |
| Safety | A failed window list removes nothing | Unit test |

## Constraints and Assumptions

### Constraints
- The chart lists no schema change for this step.
- The launcher folder holds only `launcher-{uuid}.sh` files and AppleScript files. The prune touches only the first kind.

### Assumptions
- The window title `ccl:{name}:{uuid}` carries the uuid of its launcher (ADR 0000019).

## Scenario Paths

**Happy path:** `ccl list` reconciles the sessions, finds one that ended, and the folder no longer holds its launcher. A running session keeps its launcher.

> Same as above.

**First-run path:** No `launchers/` folder exists. The prune does nothing and returns no error.

> Same as above.

**Error / sad path:** The window list fails, or a launcher can't be removed. The list still prints. The prune removes nothing after a failed window list and reports no failure for one stuck file.

> Same as above.

**Cross-session continuity:** A launcher written by a concurrent `ccl open` is younger than one minute, so the prune leaves it until its window registers.

> Same as above.

## Acceptance Criteria

- [ ] With the fake adapter, a launcher whose session has ended is gone after the next `ccl list`, and a running session's launcher stays.
- [ ] With a fake `claude` that prints the real JSON, the `claude-auth` detail reads `logged in with claude.ai`.
- [ ] If the JSON lacks the expected field, the detail prints the raw first line and the check passes.
