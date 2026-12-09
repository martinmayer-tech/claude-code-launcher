---
title: "Requirement: REQ-003 - x key"
summary: "x twice removes the selected exited session, and the first load drops old ones."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-003 - x key

**Feature:** 0000110-clear-exited-sessions
**Source:** US-002, US-003
**Priority:** must-have

## User Story

As a `ccl` user, I want `x` to remove an exited session after a second press. Then I clear one entry without leaving the TUI.

## Functional Requirements

- `x` in the sessions pane on an `exited` session shows `remove {name}? press x again to confirm, any other key cancels`.
- A second `x` calls `Backend.Forget(name)` and shows its result. Any other key cancels with `remove cancelled`.
- `x` on any other status shows `{name} is {status}. Only an exited session can be removed` and calls no backend method.
- `x` in the projects pane does nothing. The help view lists `x`, and the session footer lists it when the width allows.
- The first load calls `Backend.DropOld()` before `Sessions()`. A refresh tick calls it never. A failure of `DropOld` does not stop the load.

## Acceptance Criteria

- [ ] AC-1: two presses remove
  - Given an exited session under the cursor
  - When the human presses `x` twice
  - Then the backend receives one `Forget` call with its name
- [ ] AC-2: a live session stays
  - Given a running session under the cursor
  - When the human presses `x`
  - Then the status line names the status and the backend receives no call
- [ ] AC-3: the drop runs once
  - Given a fake backend
  - When the model starts and then handles two refresh ticks
  - Then `DropOld` ran once

## Input Validation

- [ ] Input source: key presses
- [ ] Allowed pattern: `x`
- [ ] Failure behaviour: a status line, with no removal
