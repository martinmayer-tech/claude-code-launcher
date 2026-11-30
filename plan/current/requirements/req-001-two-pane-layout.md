---
title: "Requirement: REQ-001 - Two-pane layout"
summary: "The left pane lists projects and the right pane shows the selected one."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-001 - Two-pane layout

**Skill:** [plan](../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000078-tui-project-actions
**Source:** US-001
**Priority:** must-have

## User Story

As a launcher user, I see a project's details beside the list, so that I read it unopened.

## Functional Requirements
- The left pane lists each project with its session count. The count is the number of sessions whose `Repo` equals the project's `Path`.
- The right pane shows the selected project's folder, Remote Control setting, and sessions. Sessions that match no project follow under `Other sessions`.
- At 80 columns or more, the panes sit side by side. Below 80, they stack. A width of 0 counts as 100.

## Acceptance Criteria
- [ ] AC-1: Session count
  - Given a fake backend with two projects and three sessions, two in the first project's folder
  - When a test reads the screen
  - Then the left pane shows `2` for the first project and `0` for the second
- [ ] AC-2: Detail pane
  - Given a selected project with one session and one session in no project
  - When a test reads the screen
  - Then the right pane shows the folder, `remote-control off`, the session, and an `Other sessions` heading with the other
- [ ] AC-3: Stacking
  - Given a window of 79 columns and one of 100
  - When a test reads each screen
  - Then the 79-column screen puts the right pane below the left and the 100-column screen puts it beside

## Dependencies
- none
