---
title: "Requirement: REQ-001 - external wait start"
summary: "As the human, I see the wait time of a session that ccl did not open, so that no waiting session hides its age."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-001 - external wait start

**Feature:** 0000120-waiting-sessions-show-how-long
**Source:** US-003
**Priority:** must-have

## User Story

As the human, I see the wait time of a session that `ccl` did not open, so that no waiting session hides its age.

## Functional Requirements

- `registry.External` gains `StatusUpdatedAt`, read from `statusUpdatedAt` as Unix milliseconds.
- A missing, zero, or non-number value gives the zero time. The session stays listed.

## Acceptance Criteria

- [ ] AC-1: the field reaches the caller
  - Given a session file with `statusUpdatedAt` in milliseconds
  - When the registry lists external sessions
  - Then `StatusUpdatedAt` holds that time
- [ ] AC-2: a bad value keeps the session
  - Given a file with no `statusUpdatedAt`, and one with text in it
  - When the registry lists external sessions
  - Then both sessions appear with the zero time

## Input Validation

- [ ] Input source: the Claude Code session files
- [ ] Allowed pattern: a positive whole number
- [ ] Failure behaviour: any other value gives no start time
