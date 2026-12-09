---
title: "Requirement: REQ-003 - external rows in the TUI"
summary: "The TUI shows the external label, brings a window forward on enter, and refuses c, x, and r."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-003 - external rows in the TUI

**Feature:** 0000111-show-sessions-ccl-did-not-open
**Source:** US-001, US-002, US-003
**Priority:** must-have

## User Story

As a `ccl` user, I want the sessions pane to show an external session with a label. I want `enter` to bring it forward and the other keys to leave it alone.

## Functional Requirements

- `tui.Session` holds `External bool` and `PID int`.
- A row with `External` set shows the label `external` after its badge.
- `enter` on an external row calls `Backend.FocusExternal(pid)` and shows its result in the status line.
- `c`, `x`, and `r` on an external row in the sessions pane show `{name} is a session ccl did not open. ccl cannot {close|remove|resume} it`. They call no backend method.
- The step adds no key.

## Acceptance Criteria

- [ ] AC-1: label shows
  - Given an external session in the project of the cursor
  - When the sessions pane draws
  - Then the row shows `external`
- [ ] AC-2: enter focuses by pid
  - Given the cursor on an external row
  - When `enter` runs
  - Then the backend receives `FocusExternal` with the pid and no session opens
- [ ] AC-3: other keys refuse
  - Given the cursor on an external row
  - When `c`, `x`, or `r` runs
  - Then the status line shows the refusal and the backend gets no call

## Input Validation

- [ ] Input source: key presses
- [ ] Allowed pattern: the existing key bindings
- [ ] Failure behaviour: a status line, with no backend call
