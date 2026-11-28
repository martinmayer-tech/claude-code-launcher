---
title: "Requirement: REQ-003 - Close a session"
summary: "The model closes the selected session after a second key press."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-003 - Close a session

**Skill:** [plan](../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000052-session-tui
**Source:** US-003
**Priority:** must-have

## User Story

As a launcher user, I close a session, so that I stop work from the same screen.

## Functional Requirements
- The key `c` on a selected session asks for confirmation in the status line.
- A second `c` calls `Backend.Close` with the session name. Any other key cancels.
- After the close, the model reloads the sessions and shows the result line.

## Acceptance Criteria
- [ ] AC-1: Close needs two presses
  - Given a fake backend and a selected session
  - When the key `c` arrives once
  - Then the fake backend records no close call and the status line asks for confirmation
- [ ] AC-2: Close calls the backend
  - Given a pending close confirmation
  - When the key `c` arrives again
  - Then the fake backend records one close call with the session name
- [ ] AC-3: Another key cancels
  - Given a pending close confirmation
  - When the key `x` arrives
  - Then the fake backend records no close call

## Dependencies
- REQ-001
