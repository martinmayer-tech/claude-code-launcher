---
title: "Requirement: REQ-001 - Project and session lists"
summary: "The model shows the projects with their Remote Control setting and the sessions with their status."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-001 - Project and session lists

**Skill:** [plan](../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000052-session-tui
**Source:** US-001, US-005
**Priority:** must-have

## User Story

As a launcher user, I see my projects and open sessions with their status, so that I know what runs.

## Functional Requirements
- The `tui` package defines a `Backend` interface with `Projects` and `Sessions` calls. The model owns no data.
- The model shows two lists, one for projects and one for sessions. Tab moves the focus between them.
- A project row shows its name, folder, and Remote Control setting. A session row shows its name, folder, status, and Remote Control flag.
- An empty project list shows a line that names `ccl project add`. An empty session list shows `no sessions`.
- A failed backend call shows its error in the status line. The program stays open.

## Acceptance Criteria
- [ ] AC-1: Both lists show
  - Given a fake backend with two projects and one running session
  - When the model loads and renders
  - Then the view holds both project names, the Remote Control setting, and the session status
- [ ] AC-2: Empty state
  - Given a fake backend with no projects
  - When the model renders
  - Then the view names `ccl project add`
- [ ] AC-3: An error stays on screen
  - Given a fake backend whose `Sessions` call fails
  - When the model handles the result
  - Then the status line shows the error and the model keeps running

## Dependencies
- Step 1 and step 2 of initiative 0000041 (the `projects` store and the setting)
