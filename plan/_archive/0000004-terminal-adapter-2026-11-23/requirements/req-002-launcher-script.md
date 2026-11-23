---
title: "Requirement: REQ-002 - Launcher script"
summary: "A private launcher script runs exec claude with every argument quoted."
status: "active"
version: "0.3.0"
---
# Requirement: REQ-002 - Launcher script

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000004-terminal-adapter
**Source:** US-002
**Priority:** must-have

## User Story

As an operator, I name a repo with quotes or `$()`, so that the name reaches `claude` as one argument.

## Functional Requirements
- `Open` writes the launcher into the launcher folder with mode `0700`.
- `Open` creates the launcher folder with mode `0700`. An existing folder that group or others can access is an error.
- The launcher changes to the working folder, then runs `exec` on the command with each argument in single quotes.
- A single quote inside a value becomes `'\''`.
- Terminal runs only the launcher path, never a command built from a name.

## Input Validation

- [x] Input source: the repo name, the working folder, and the arguments that the caller passes
- [x] Allowed character pattern: any character except a control character in the name. Arguments take any byte except NUL.
- [x] maximum length: 255 characters for the name
- [x] Failure behaviour: return an invalid-request error and write no file
- [x] Logging policy: the adapter logs nothing

## Acceptance Criteria
- [ ] AC-1: Hostile values stay one argument
  - Given arguments that hold quotes, spaces, `$()`, and backticks
  - When the launcher runs with a stub command that prints its arguments
  - Then the stub receives each value unchanged as one argument
- [ ] AC-2: File mode
  - Given a new launcher folder
  - When `Open` writes a launcher
  - Then the folder has mode `0700` and the launcher has mode `0700`
- [ ] AC-3: Shared folder
  - Given a launcher folder that others can read
  - When a caller opens a window
  - Then `Open` returns an error and writes no launcher

## Dependencies
- REQ-001
