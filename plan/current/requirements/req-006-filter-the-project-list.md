---
title: "Requirement: REQ-006 - Filter the project list"
summary: "The `/` key filters the list by name as the human types."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-006 - Filter the project list

**Skill:** [plan](../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000078-tui-project-actions
**Source:** US-004
**Priority:** must-have

## User Story

As a launcher user, I filter the list, so that a long list stays usable.

## Functional Requirements
- `/` starts a filter prompt. Each key narrows the list to names that hold the text, ignoring case.
- `enter` keeps the filter and returns to the list. `esc` clears the filter.
- Every project key acts on the project under the cursor in the filtered list.

## Acceptance Criteria
- [ ] AC-1: Narrow
  - Given projects `alpha`, `beta`, and `alpine`
  - When a test presses `/` and types `alp`
  - Then the left pane lists `alpha` and `alpine` and not `beta`
- [ ] AC-2: Clear
  - Given a filter set to `alp`
  - When a test presses `esc`
  - Then the left pane lists all three projects
- [ ] AC-3: Act on the filtered row
  - Given a filter that leaves `alpine`
  - When a test presses `enter`, then `o`
  - Then the backend received `Open("alpine")`

## Dependencies
- none
