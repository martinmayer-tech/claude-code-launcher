---
title: "Feature Brief - Fix the stale chart link in the projects proposal"
summary: "Point one docs link at the archived chart of initiative 0000089."
status: "approved"
version: "0.1.0"
---
# Feature Brief - Fix the stale chart link in the projects proposal

**Feature ID:** 0000101-fix-the-stale-chart-link

## Business Goal

Line 18 of the projects root-setting proposal cites `plan/current-initiative/initiative.md`. Delivery of initiative 0000089 moved that chart into the archive, so the link now points at the wrong initiative. The link must reach the archived chart.

## Features

| Feature | User Stories | Priority | Wave |
|---------|-------------|----------|------|
| Fix the stale chart link | As a reader of the projects docs, I follow the schema-change link, so that I reach the chart that approved the change. | must-have | 1 |

## Waves

One wave.

## Target Architecture

### Components

| Component | Type | New or Existing | Responsibility |
|-----------|------|-----------------|---------------|
| projects | component-pack | existing | Owns the proposal file under change |

### Data Ownership

No data changes.

### Integration Points

None.

## Stack

Go. The change touches Markdown only.

## Scope Boundaries

### In Scope
- Change the path on line 18 of `src/projects/docs/migrations/proposed-projects-root-setting.md` to `plan/_archive/0000089-ccl-backlog-sweep-initiative-2026-12-06/initiative.md`.

### Out of Scope
- Any other file. The pack gap that let a step write the link belongs to Zero entry 0000798.

### Deferred
- None.

## Non-Functional Requirements

None.

## Constraints and Assumptions

### Constraints
- The `gate-write` hook allows the edit only after a confirmed design lists the folder.

### Assumptions
- The archive folder `plan/_archive/0000089-ccl-backlog-sweep-initiative-2026-12-06/` holds `initiative.md`.

## Scenario Paths

**Happy path:** A reader opens the link and reaches the archived chart.

> Done.

**First-run path:** Not applicable.

> None.

**Error / sad path:** A wrong path leaves the link broken.

> The check greps for the path and tests that the file exists.

**Cross-session continuity:** One commit holds the change, so an interruption leaves no partial state.

> None.

## Acceptance Criteria

- [ ] `grep -rn "plan/current-initiative" src` finds no match.
- [ ] Line 18 names `plan/_archive/0000089-ccl-backlog-sweep-initiative-2026-12-06/initiative.md`, and that file exists.
