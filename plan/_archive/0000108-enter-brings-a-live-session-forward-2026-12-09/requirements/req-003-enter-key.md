---
title: "Requirement: REQ-003 - enter key"
summary: "Enter in the sessions pane focuses a live session and explains an ended one. O keeps opening."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-003 - enter key

**Feature:** 0000108-enter-brings-a-live-session-forward
**Source:** US-001, US-002
**Priority:** must-have

## User Story

As a `ccl` user, I want `enter` to bring a live session forward or tell me to resume. Then `enter` never opens an unwanted session.

## Functional Requirements

- The `Open` binding holds only `o`. It opens a new session in both panes.
- In the sessions pane, `enter` on a `running` or `waiting` session calls `Backend.Focus` with the session name and opens nothing.
- In the sessions pane, `enter` on any other status sets a status line that names the session and `r`, and calls nothing.
- With no session under the cursor, `enter` shows `no session selected`.
- In the projects pane, `enter` still opens a session.
- The sessions footer and the help view list `enter` as focus. A click on a row selects it and focuses nothing.

## Acceptance Criteria

- [ ] AC-1: enter focuses a running session
  - Given a fake backend with a running session in the sessions pane
  - When `enter` runs
  - Then the backend records `Focus` with the session name and no `Open`
- [ ] AC-2: enter explains an ended session
  - Given a fake backend with an exited session in the sessions pane
  - When `enter` runs
  - Then the backend records no `Focus` and no `Open`, and the status line names `r`
- [ ] AC-3: the other keys keep their meaning
  - Given the projects pane, or the sessions pane with `o`
  - When `enter` or `o` runs
  - Then the backend records `Open` for the project

## Input Validation

- [ ] Input source: a key press
- [ ] Allowed pattern: `enter` and `o`
- [ ] Failure behaviour: a status line, with no backend call
