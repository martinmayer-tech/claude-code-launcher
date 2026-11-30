---
title: "Requirement: REQ-002 - Header with version and counts"
summary: "The first line shows the version, the project count, and the running count."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-002 - Header with version and counts

**Skill:** [plan](../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000080-colourful-tui
**Source:** US-002
**Priority:** must-have

## User Story

As a launcher user, I see the version and two counts at the top, so that I know the state at a glance.

## Functional Requirements
- The first line of the screen reads `ccl {version} · {n} projects · {k} running`.
- The counts read the project and session lists and ignore the filter.
- The header takes one line and one blank line, so the pane geometry does not move.

## Acceptance Criteria
- [ ] AC-1: Header text
  - Given a model with a version and 2 projects and 1 running session
  - When a test reads the first line
  - Then it names the version, 2 projects, and 1 running
- [ ] AC-2: Empty lists
  - Given a model with no project and no session
  - When a test reads the first line
  - Then it shows 0 projects and 0 running
- [ ] AC-3: Pane geometry
  - Given a header on the screen
  - When a test reads the row of the first pane border
  - Then it is row 2, as before

## Dependencies
- none
