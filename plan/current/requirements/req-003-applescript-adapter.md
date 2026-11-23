---
title: "Requirement: REQ-003 - AppleScript adapter"
summary: "One fixed AppleScript file per operation, called through osascript with argv."
status: "active"
version: "0.3.0"
---
# Requirement: REQ-003 - AppleScript adapter

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000004-terminal-adapter
**Source:** US-003
**Priority:** must-have

## User Story

As a maintainer, I rely on one fixed script per operation, so that no user text enters AppleScript source.

## Functional Requirements
- The package embeds `open.applescript` and `close.applescript`. Each reads its values from `on run argv`.
- The adapter runs `/usr/bin/osascript {file} {args...}` through `exec.Command`, with no shell.
- The open call passes the launcher path and the title as arguments. The close call passes the window id.
- The adapter writes the script files into the launcher folder before it runs them.
- The open script returns the window id and the tab tty. The adapter parses them.
- `osacompile` compiles both script files in CI.

## Acceptance Criteria
- [ ] AC-1: Fixed argv
  - Given a recording runner
  - When the adapter opens a window named with quotes and `$()`
  - Then the runner receives `/usr/bin/osascript`, the script path, the launcher path, and the title as separate arguments
- [ ] AC-2: No user text in source
  - Given the script files that the adapter wrote
  - When a test reads them after an open with a hostile name
  - Then each file equals the embedded source and holds no part of the name
- [ ] AC-3: Result parsing
  - Given a runner that prints `42` and `/dev/ttys003` separated by a tab
  - When the adapter opens a window
  - Then the window id is `42` and the tty is `/dev/ttys003`

## Dependencies
- REQ-001
- REQ-002
