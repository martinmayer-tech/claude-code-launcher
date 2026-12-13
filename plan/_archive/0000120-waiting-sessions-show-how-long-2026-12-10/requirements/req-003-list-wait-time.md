---
title: "Requirement: REQ-003 - list wait time"
summary: "As the human, I read the wait time in ccl list and its JSON, so that a script can sort by it."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-003 - list wait time

**Feature:** 0000120-waiting-sessions-show-how-long
**Source:** US-002
**Priority:** must-have

## User Story

As the human, I read the wait time in `ccl list` and its JSON, so that a script can sort by it.

## Functional Requirements

- `cli` takes the start from the entry's `updatedAt`, or from `StatusUpdatedAt` for an external session.
- `Backend.Sessions` sets `WaitingSince` on a waiting session only.
- The status column of `ccl list` shows the wait text and keeps the columns aligned.
- `--json` adds `waitingSince` in RFC 3339 form on a waiting session only. `status` stays `waiting`.

## Acceptance Criteria

- [ ] AC-1: the list shows both kinds
  - Given a fixed clock, an entry 12 minutes into its wait, and an external session 3 hours into its wait
  - When `ccl list` runs
  - Then the rows read `waiting 12m` and `waiting 3h`
- [ ] AC-2: the JSON marks waiting sessions only
  - Given a waiting session and a running session
  - When `ccl list --json` runs
  - Then only the first holds `waitingSince`
- [ ] AC-3: the backend passes the start
  - Given a waiting entry and a waiting external session
  - When `Backend.Sessions` runs
  - Then each row holds its start time
