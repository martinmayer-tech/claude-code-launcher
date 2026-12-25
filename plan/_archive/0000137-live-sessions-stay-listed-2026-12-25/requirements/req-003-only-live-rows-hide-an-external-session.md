---
title: "Requirement: REQ-003 - Only live rows hide an external session"
summary: "External skips a session id only when a live row holds it."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-003 - Only live rows hide an external session

**Feature:** 0000137-live-sessions-stay-listed
**Source:** US-002
**Priority:** must-have

## User Story

As a ccl user, I see every live session, so that a wrong `exited` row never hides one.

## Functional Requirements
- `External` skips a session file whose id a live row holds.
- A session file whose id only an `exited` row holds stays in the external list.

## Acceptance Criteria
- [ ] AC-1: an exited row hides nothing
  - Given an exited entry for X on a tty with no live process
  - And a live session file that names X
  - When the registry lists external sessions
  - Then the list holds the file for X
- [ ] AC-2: a live row still hides its id
  - Given a running entry for X
  - And a live session file that names X
  - When the registry lists external sessions
  - Then the list does not hold the file for X

## Dependencies
- REQ-002
