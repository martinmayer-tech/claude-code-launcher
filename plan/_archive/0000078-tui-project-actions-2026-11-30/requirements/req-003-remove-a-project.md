---
title: "Requirement: REQ-003 - Remove a project"
summary: "The `d` key removes a project after a `y` confirmation."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-003 - Remove a project

**Skill:** [plan](../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000078-tui-project-actions
**Source:** US-002
**Priority:** must-have

## User Story

As a launcher user, I remove a project with one key, so that I never leave the TUI.

## Functional Requirements
- `d` asks `remove {name}? y confirms, any other key cancels. Its sessions keep running.`
- `y` calls `Backend.RemoveProject(name)` and the list reloads. Any other key cancels with no call.
- With no project, `d` shows `no project selected` and calls nothing.

## Acceptance Criteria
- [ ] AC-1: Confirm
  - Given a selected project `alpha`
  - When a test presses `d` and reads the status line
  - Then the line names `alpha` and says its sessions keep running
- [ ] AC-2: Remove
  - Given an open confirmation
  - When a test presses `y`
  - Then the backend received `RemoveProject("alpha")` and the status line shows the result
- [ ] AC-3: Cancel
  - Given an open confirmation
  - When a test presses `n`
  - Then the backend received no remove call and the status line reads `remove cancelled`

## Dependencies
- none
