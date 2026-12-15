---
title: "Feature Brief - Wide project names fit the row"
summary: "Entry 0000124 asks whether a wide project name can overfill a row. The evidence says no."
status: "approved"
version: "0.1.0"
---
# Feature Brief - Wide project names fit the row

**Feature ID:** 0000133-wide-project-names-fit-the-row

## Business Goal

Entry 0000124 says the TUI measures a project name differently from the box that draws it. Some emoji names would then overfill the row. The step checks whether such a name can reach the row at all.

## Features

| Feature | User Stories | Priority | Wave |
|---------|-------------|----------|------|
| Close entry 0000124 with evidence | As a maintainer, I see why no code ships, so that the backlog holds no false defect. | must-have | 1 |

## Scope Boundaries

### In Scope
- Record the evidence that no wide name reaches the row.
- Delete backlog entry 0000124 and regenerate the index.

### Out of Scope
- Any change to `src/tui/layout.go`.
- Any change to the project name rule.

### Deferred
- none

## Acceptance Criteria

- [x] P0 shows that no wide name can reach the row (see `discovery.md`).
