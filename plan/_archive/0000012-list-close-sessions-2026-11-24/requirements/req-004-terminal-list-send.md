---
title: "Requirement: REQ-004 - List windows and type a line"
summary: "The terminal adapter lists ccl windows and types one line into a window, and Close removes the launcher by title."
status: "active"
version: "0.7.0"
---
# Requirement: REQ-004 - List windows and type a line

**Skill:** [plan](../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000012-list-close-sessions
**Source:** US-004
**Priority:** must-have

## User Story

As a maintainer, I need the terminal adapter to list windows and type a line, so that list and close work on real Terminal.

## Functional Requirements
- `Lister.List(ctx)` returns each Terminal window with its id, tty, and custom title. `AppleScript` runs the fixed `list.applescript`, and `Fake` returns its open windows.
- `Sender.Send(ctx, window, text)` types one line into the window's tab. `AppleScript` runs the fixed `send.applescript` with the window id and the text as argv.
- `Send` refuses empty text, text with a control character or NUL, and text longer than 255 characters, with `ErrInvalid`.
- `Fake.Send` records the line. It fails with `ErrWindowNotFound` for an unknown window.
- `AppleScript.Close` removes `launcher-{uuid}.sh` when the window has no launcher path but a title of the form `ccl:{name}:{uuid}` with a valid UUID.
- The `Terminal` interface keeps its two methods.

## Acceptance Criteria
- [ ] AC-1: List parses windows
  - Given a runner that returns two tab-separated window lines
  - When `AppleScript.List` runs
  - Then it returns two windows with their id, tty, and title, and it passes no caller value to the script source
- [ ] AC-2: Send passes fixed text through argv
  - Given a runner that records its arguments
  - When `AppleScript.Send` runs with `/exit`
  - Then the arguments hold the script path, the window id, and `/exit`, and a control character in the text returns `ErrInvalid`
- [ ] AC-3: Close removes the launcher by title
  - Given a window with an empty launcher path, a valid title, and a launcher file in the folder
  - When `AppleScript.Close` runs
  - Then the launcher file is gone, and a title with an invalid UUID removes nothing

## Dependencies
- Step 2 (`terminal`).
