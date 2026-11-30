---
title: "Requirement: REQ-008 - Mouse"
summary: "A click selects a row and focuses its pane and the wheel scrolls."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-008 - Mouse

**Skill:** [plan](../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000078-tui-project-actions
**Source:** US-005
**Priority:** should-have

## User Story

As a launcher user, I click a row and scroll the wheel, so that I use the TUI without the keyboard.

## Functional Requirements
- The view sets the cell-motion mouse mode.
- A left click on a row selects it and focuses its pane. A click inside a pane focuses it.
- The wheel moves the cursor of the pane under the pointer. The view and the hit test share one row geometry.

## Acceptance Criteria
- [ ] AC-1: Click a project
  - Given side-by-side panes and three projects
  - When a test clicks the third project row
  - Then the cursor sits on the third project and the project pane has focus
- [ ] AC-2: Click a session
  - Given a project with two sessions
  - When a test clicks the second session row
  - Then the session cursor sits on it and the session pane has focus
- [ ] AC-3: Wheel
  - Given three projects and the cursor on the first
  - When a test sends a wheel-down over the left pane
  - Then the cursor moves to the second project

## Dependencies
- none
