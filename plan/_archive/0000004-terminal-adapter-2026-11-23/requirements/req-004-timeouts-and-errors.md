---
title: "Requirement: REQ-004 - Timeouts and error mapping"
summary: "Every call has a timeout, and osascript errors map to named errors."
status: "active"
version: "0.3.0"
---
# Requirement: REQ-004 - Timeouts and error mapping

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000004-terminal-adapter
**Source:** US-004
**Priority:** must-have

## User Story

As an operator, I see a clear permission error, so that I know to grant Automation access.

## Functional Requirements
- Each call runs under a timeout. The default is 15 seconds and the caller may set another.
- A call that outlives its timeout returns `ErrTimeout`.
- An osascript failure with error -1743 returns `ErrPermission`. Its message names the Automation setting.
- An osascript failure with error -1728 on close returns `ErrWindowNotFound`.
- Any other failure returns an error that holds the exit status and the osascript message.
- A successful close removes the launcher file. A missing file is not an error.

## Acceptance Criteria
- [ ] AC-1: Timeout
  - Given a runner that waits for its context
  - When the adapter opens a window with a 20 millisecond timeout
  - Then `Open` returns `ErrTimeout` before one second passes
- [ ] AC-2: Permission
  - Given a runner that fails with a message holding `(-1743)`
  - When the adapter opens a window
  - Then `Open` returns `ErrPermission` and the message names Automation
- [ ] AC-3: Missing window
  - Given a runner that fails with a message holding `(-1728)`
  - When the adapter closes a window
  - Then `Close` returns `ErrWindowNotFound`

## Dependencies
- REQ-003
