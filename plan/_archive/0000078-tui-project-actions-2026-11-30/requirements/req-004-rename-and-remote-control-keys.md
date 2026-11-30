---
title: "Requirement: REQ-004 - Rename and Remote Control keys"
summary: "The `e` key renames a project and the `t` key toggles Remote Control."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-004 - Rename and Remote Control keys

**Skill:** [plan](../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000078-tui-project-actions
**Source:** US-002
**Priority:** must-have

## User Story

As a launcher user, I rename a project or toggle Remote Control with one key, so that I never leave the TUI.

## Functional Requirements
- `e` opens a name prompt filled with the current name. `enter` calls `Backend.RenameProject(old, new)`.
- `t` calls `Backend.SetRemoteControl(name, !current)` and asks no confirmation.
- `enter` and `o` open a session and `r` lists past sessions, as `o` and `r` do today.

## Acceptance Criteria
- [ ] AC-1: Rename
  - Given a selected project `alpha`
  - When a test presses `e`, edits the name to `beta`, and presses `enter`
  - Then the backend received `RenameProject("alpha", "beta")`
- [ ] AC-2: Toggle
  - Given a project with Remote Control off
  - When a test presses `t`
  - Then the backend received `SetRemoteControl("alpha", true)`
- [ ] AC-3: Open and resume
  - Given a selected project
  - When a test presses `enter`, `o`, and `r` in turn
  - Then `enter` and `o` each called `Open` and `r` listed the past sessions

## Dependencies
- none
