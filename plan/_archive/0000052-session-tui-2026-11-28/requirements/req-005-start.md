---
title: "Requirement: REQ-005 - Start from ccl"
summary: "`ccl` with no arguments on a terminal, and `ccl tui`, start the TUI. `ccl --help` still prints help."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-005 - Start from ccl

**Skill:** [plan](../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000052-session-tui
**Source:** US-006
**Priority:** must-have

## User Story

As a launcher user, I run `ccl` or `ccl tui` to open the screen, so that I need no new habit.

## Functional Requirements
- `ccl tui` registers as a command and starts the TUI through a swappable starter.
- `cli.Run` starts the TUI when no argument remains, `--json` is absent, and standard output is a terminal.
- With `--json`, or when standard output isn't a terminal, `ccl` with no arguments prints help as before.
- `ccl --help`, `-h`, and `help` print help.
- The `cli` backend maps the existing packages to the `Backend` interface.

## Acceptance Criteria
- [ ] AC-1: No arguments start the TUI
  - Given a swapped starter and a terminal check that returns true
  - When `Run` gets no arguments
  - Then the starter runs once and help stays silent
- [ ] AC-2: Help still prints
  - Given a swapped starter
  - When `Run` gets `--help`
  - Then help prints and the starter does not run
- [ ] AC-3: A pipe prints help
  - Given a terminal check that returns false
  - When `Run` gets no arguments
  - Then help prints and the starter does not run

## Dependencies
- REQ-001
