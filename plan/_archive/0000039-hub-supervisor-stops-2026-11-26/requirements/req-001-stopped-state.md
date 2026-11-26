---
title: "Requirement: REQ-001 - Supervisor stops after failed starts"
summary: "Supervisor stops after failed starts."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-001 - Supervisor stops after failed starts

**Skill:** [plan](../skills/ravintio-plan/SKILL.md)
**Feature:** 0000039-hub-supervisor-stops
**Source:** US-001
**Priority:** must-have

## User Story

As a ccl user, I want the supervisor to stop after 3 failed starts, so that it opens no windows without end.

## Functional Requirements
- After 3 starts inside the backoff window with no hub running, `Ensure` writes the state `stopped` to `hub-health.json`.
- While the state is `stopped`, `Ensure` opens nothing and returns the action `stopped`.
- Schema version stays 1.

## Acceptance Criteria
- [ ] AC-1: Third failure stops the supervisor
  - Given a hub that never starts and an injected clock
  - When `Ensure` runs once a minute for 2 hours
  - Then the terminal holds 3 windows and the health file reads `stopped`
- [ ] AC-2: Time does not clear the state
  - Given the stopped state and a clock 11 minutes later
  - When `Ensure` runs
  - Then it opens no window

## Dependencies
- None.
