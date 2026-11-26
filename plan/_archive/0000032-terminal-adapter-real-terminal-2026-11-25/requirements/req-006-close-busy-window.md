---
title: "Requirement: REQ-006 - Close a window that runs a program"
summary: "Close a window that runs a program, and report a missing window as not found."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-006 - Close a window that runs a program

**Skill:** [plan](../skills/ravintio-plan/SKILL.md)
**Feature:** 0000032-terminal-adapter-real-terminal
**Source:** US-006
**Priority:** must-have

## User Story

As a ccl user, I close a session that still runs a program, so that its Terminal window closes.

## Functional Requirements
- `close.applescript` hangs up the programs on the window's tty before it closes the window.
- The adapter maps AppleScript errors -1728 and -1719 to `ErrWindowNotFound`.

## Acceptance Criteria
- [ ] AC-1: Busy window closes
  - Given a window that runs `sleep 30` on real Terminal
  - When `Close` runs
  - Then the window is gone and a second `Close` returns `ErrWindowNotFound`
- [ ] AC-2: Invalid index maps
  - Given osascript output with error -1719
  - When `Close` fails
  - Then the error is `ErrWindowNotFound`

## Dependencies
- ADR-0000020.
