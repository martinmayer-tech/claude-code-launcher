---
title: "Requirement: REQ-004 - waiting notification"
summary: "A session that changes to waiting sends one notification while the TUI runs."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-004 - waiting notification

**Feature:** 0000109-waiting-sessions-stand-out
**Source:** US-002
**Priority:** must-have

## User Story

As a `ccl` user, I want one notification when a session starts to wait. Then I learn of it from another window.

## Functional Requirements

- A refresh that finds a session in `waiting`, where the last refresh held it in another status, sends one notification.
- The first load sends none, and a session that stays `waiting` sends none.
- The model asks `Backend.NotifyEnabled()` first. If it returns false, it calls no `Notify`.
- The title is `ccl`. The text names the session and its project, as `Session alpha in project api waits for you`. A session in no project names only the session.
- The call runs in a command, so a key press never waits for it.
- A failed call shows `error: ` and the message in the status line, and the TUI keeps running.
- Motion on or off makes no difference.

## Acceptance Criteria

- [ ] AC-1: one change sends one notification
  - Given a fake session that moves from `running` to `waiting`
  - When the refresh runs, then runs again with no change
  - Then the fake backend holds one notification that names the session and its project
- [ ] AC-2: the first load sends none
  - Given a session that is `waiting` on the first load
  - When the load ends
  - Then the fake backend holds no notification
- [ ] AC-3: the setting off sends none
  - Given `NotifyEnabled` returns false
  - When a session moves to `waiting`
  - Then the fake backend holds no notification

## Input Validation

- [ ] Input source: the session list from the backend
- [ ] Allowed pattern: the status `waiting`
- [ ] Failure behaviour: the status line shows the error
