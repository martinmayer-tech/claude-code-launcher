---
title: "Requirement: REQ-002 - Start clears the stopped state"
summary: "Start clears the stopped state."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-002 - Start clears the stopped state

**Skill:** [plan](../skills/ravintio-plan/SKILL.md)
**Feature:** 0000039-hub-supervisor-stops
**Source:** US-002
**Priority:** must-have

## User Story

As a ccl user, I run `ccl hub start`, so that the supervisor resumes.

## Functional Requirements
- `hub.ClearStopped(dir)` resets the state to `ok` and drops the start history.
- `ccl hub start` calls it before the start.

## Acceptance Criteria
- [ ] AC-1: Start clears the state
  - Given a health file in the stopped state
  - When a test runs `ccl hub start` with fakes
  - Then the health file reads `ok` with no starts
- [ ] AC-2: The supervisor works again
  - Given a cleared state
  - When `Ensure` runs
  - Then it starts the hub

## Dependencies
- REQ-001.
