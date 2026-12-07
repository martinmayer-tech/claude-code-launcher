---
title: "Requirement: REQ-002 - copy on select"
summary: "A left-button drag selects text in every view, and the release copies it through the backend."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-002 - copy on select

**Feature:** 0000100-copy-and-paste-in-the-tui
**Source:** US-002
**Priority:** must-have

## User Story

As a `ccl` user, I drag over any text on screen, so that it reaches the clipboard on release.

## Functional Requirements

- A left press records the anchor cell. A left-button motion moves the other end of the selection.
- The selection covers the plain text of the screen from the anchor to the pointer in reading order.
- The screen draws the selection in reverse video.
- A release with the pointer off the anchor calls `Backend.Copy` with the selected text. Each line loses its trailing spaces.
- The status line then shows `{n} characters copied`, where `n` counts the copied characters. One character reads `1 character copied`.
- A copy error shows on the status line.
- A press and release on one cell clears the selection and copies nothing. The press still selects the row under it.
- A key press or a new press clears the shown selection.
- The selection works in the pane view, the help view, the past-session view, the prompts, and the footer.
- No key copies text. `c` keeps closing a session.

## Acceptance Criteria

- [ ] AC-1: a drag copies the text under it
  - Given the project pane shows a project path
  - When a press, motion, and release cover that text
  - Then the backend receives exactly that text and the status line shows its count
- [ ] AC-2: a drag works in every view
  - Given the help view, the past-session view, and a prompt
  - When a drag covers text in each
  - Then the backend receives the text under the drag each time
- [ ] AC-3: a click with no motion only selects a row
  - Given the project pane lists two projects
  - When a press and a release land on the second row
  - Then the row selection moves and the backend gets no copy
- [ ] AC-4: the selection shows in reverse video
  - Given a drag is in progress
  - When the screen draws
  - Then the selected cells carry the reverse attribute and the plain text stays the same

## Input Validation

- [ ] Input source: mouse events and the rendered screen text
- [ ] Allowed pattern: cells inside the window
- [ ] Failure behaviour: a pointer outside the window clamps to the nearest cell
