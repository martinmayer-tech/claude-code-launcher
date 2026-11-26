---
title: "Requirement: REQ-004 - ccl hub ensure reports the stopped state"
summary: "ccl hub ensure reports the stopped state."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-004 - ccl hub ensure reports the stopped state

**Skill:** [plan](../skills/ravintio-plan/SKILL.md)
**Feature:** 0000039-hub-supervisor-stops
**Source:** US-004
**Priority:** must-have

## User Story

As a ccl user, I read the `ccl hub ensure` output and log line, so that I know the supervisor stopped and how to fix it.

## Functional Requirements
- `ccl hub ensure` prints that the supervisor stopped and names `ccl hub start` as the fix.
- The JSON output holds `action` set to `stopped`.
- The command adds no new command.

## Acceptance Criteria
- [ ] AC-1: The text names the fix
  - Given the stopped state
  - When a test runs `ccl hub ensure`
  - Then the output holds `stopped` and `ccl hub start`
- [ ] AC-2: The JSON names the action
  - Given the stopped state and the JSON flag
  - When a test runs `ccl hub ensure`
  - Then the field `action` reads `stopped`

## Dependencies
- REQ-001.
