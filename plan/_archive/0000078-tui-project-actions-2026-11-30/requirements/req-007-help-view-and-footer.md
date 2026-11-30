---
title: "Requirement: REQ-007 - Help view and footer"
summary: "The `?` key shows every key and the footer shows the focused pane's keys."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-007 - Help view and footer

**Skill:** [plan](../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000078-tui-project-actions
**Source:** US-004
**Priority:** must-have

## User Story

As a launcher user, I read every key, so that many keys stay usable.

## Functional Requirements
- `?` toggles a full help view that lists every key, including `s`, `R`, and `u`.
- The footer shows the keys of the focused pane only.
- `esc` closes the help view.

## Acceptance Criteria
- [ ] AC-1: Full help
  - Given the project pane
  - When a test presses `?`
  - Then the screen lists `add`, `remove`, `rename`, `filter`, `snapshot`, `restore`, and `update`
- [ ] AC-2: Footer
  - Given the project pane and then the session pane
  - When a test reads the footer of each
  - Then the project footer lists `add` and `rename` and the session footer lists `close` and not `add`
- [ ] AC-3: Close
  - Given an open help view
  - When a test presses `esc`
  - Then the help view is gone

## Dependencies
- none
