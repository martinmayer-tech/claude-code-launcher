---
title: "Requirement: REQ-006 - Refresh every 2 seconds"
summary: "The model reloads the session list on a 2-second tick."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-006 - Refresh every 2 seconds

**Skill:** [plan](../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000052-session-tui
**Source:** US-001
**Priority:** must-have

## User Story

As a launcher user, I see my projects and open sessions with their status, so that I know what runs.

## Functional Requirements
- The model starts a 2-second timer at start-up. Each tick loads the sessions and starts the next timer.
- The interval is a package constant of 2 seconds.
- A tick message that arrives while the model quits starts no new timer.

## Acceptance Criteria
- [ ] AC-1: The first command starts the timer
  - Given a new model
  - When `Init` runs
  - Then the commands include a tick with a 2-second interval
- [ ] AC-2: A tick reloads
  - Given a fake backend
  - When a tick message arrives
  - Then the fake backend records a session load and the model schedules the next tick

## Dependencies
- REQ-001
