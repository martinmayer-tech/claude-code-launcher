---
title: "Requirement: REQ-001 - Terminal interface and fake"
summary: "A Go interface opens and closes windows, and a fake serves tests."
status: "active"
version: "0.2.0"
---
# Requirement: REQ-001 - Terminal interface and fake

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000004-terminal-adapter
**Source:** US-001
**Priority:** must-have

## User Story

As a step author, I call a Go interface, so that my tests open no real window.

## Functional Requirements
- The `Terminal` interface has `Open(ctx, OpenRequest) (Window, error)` and `Close(ctx, Window) error`.
- `OpenRequest` holds the window name, the working folder, the command, and its arguments.
- `Open` returns a `Window` with the window id, the tab tty, the title, and the launcher path.
- The title reads `ccl:{name}:{uuid}`. The uuid comes from an injectable generator.
- `Open` rejects an empty name, a name with a control character, an empty folder, and an empty command.
- The fake records each open and close, and fails a close for an unknown window.

## Acceptance Criteria
- [ ] AC-1: Open through the fake
  - Given a fake terminal with a fixed uuid generator
  - When a caller opens a window named `api`
  - Then the window title is `ccl:api:` followed by that uuid and the fake lists the window
- [ ] AC-2: Invalid request
  - Given a request whose name holds a newline
  - When a caller opens it
  - Then `Open` returns an invalid-request error and writes no launcher file
- [ ] AC-3: Close
  - Given an open window in the fake
  - When a caller closes it twice
  - Then the first call succeeds and the second returns a not-found error

## Dependencies
- none
