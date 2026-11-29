---
title: "Requirement: REQ-003 - A help flag runs nothing"
summary: "A help flag among other arguments shows help and runs no command."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-003 - A help flag runs nothing

**Skill:** [plan](../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000064-standard-cli-help
**Source:** US-003
**Priority:** must-have

## User Story

As a launcher user, I add a help flag to any call, so that the command shows help and does nothing else.

## Functional Requirements
- `Run` scans the arguments after the command name. If one equals `-h` or `--help`, `Run` prints the page and returns 0 before the command runs.
- `ccl project add . --help` adds no project and opens no window.
- `ccl help {command}` runs no command.
- Help starts no TUI. `ccl tui --help` prints the page and exits 0.

## Acceptance Criteria
- [ ] AC-1: A command with a help flag does not run
  - Given a command registered with a function that records its call
  - When the human passes `--help` after other arguments
  - Then the function never runs and the exit code is 0
- [ ] AC-2: project add opens no window
  - Given a fake opener
  - When the human runs `ccl project add {folder} --help`
  - Then the fake opener receives no call and the project store holds no project

## Dependencies
- REQ-001
