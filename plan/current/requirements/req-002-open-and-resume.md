---
title: "Requirement: REQ-002 - Open and resume"
summary: "The model opens a session for the selected project and resumes a past session."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-002 - Open and resume

**Skill:** [plan](../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000052-session-tui
**Source:** US-002
**Priority:** must-have

## User Story

As a launcher user, I open or resume a session for a project, so that I start work without typing a command.

## Functional Requirements
- The key `o` on a selected project calls `Backend.Open` with the project name.
- The key `r` on a selected project loads the past sessions through `Backend.PastSessions` and shows them as a list. Enter calls `Backend.Resume` with the project name and the session id. Escape returns to the lists.
- After an open or a resume, the model reloads the sessions and shows the result line in the status line.
- A failed call shows its error in the status line.

## Acceptance Criteria
- [ ] AC-1: Open calls the backend
  - Given a fake backend and a selected project
  - When the key `o` arrives
  - Then the fake backend records one open call for that project
- [ ] AC-2: Resume calls the backend
  - Given a fake backend with one past session
  - When the keys `r` and enter arrive
  - Then the fake backend records one resume call with the project and the session id
- [ ] AC-3: A failed open shows an error
  - Given a fake backend whose `Open` call fails
  - When the key `o` arrives
  - Then the status line shows the error

## Dependencies
- REQ-001
