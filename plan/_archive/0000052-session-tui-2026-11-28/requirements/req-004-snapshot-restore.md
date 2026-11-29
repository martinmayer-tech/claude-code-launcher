---
title: "Requirement: REQ-004 - Snapshot and restore"
summary: "The model runs snapshot and restore through the backend."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-004 - Snapshot and restore

**Skill:** [plan](../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000052-session-tui
**Source:** US-004
**Priority:** should-have

## User Story

As a launcher user, I snapshot and restore sessions from the screen, so that I survive a restart.

## Functional Requirements
- The key `s` calls `Backend.Snapshot`. The key `R` calls `Backend.Restore`.
- The status line shows the text that the backend returns, or its error.
- After either call, the model reloads the sessions.

## Acceptance Criteria
- [ ] AC-1: Snapshot calls the backend
  - Given a fake backend
  - When the key `s` arrives
  - Then the fake backend records one snapshot call
- [ ] AC-2: Restore calls the backend
  - Given a fake backend
  - When the key `R` arrives
  - Then the fake backend records one restore call

## Dependencies
- REQ-001
