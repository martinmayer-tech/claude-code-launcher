---
title: "Requirement: REQ-005 - Rename command"
summary: "`ccl project rename {old} {new}` renames a project folder in place."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-005 - Rename command

**Skill:** [plan](../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000078-tui-project-actions
**Source:** US-003
**Priority:** must-have

## User Story

As a launcher user, I run `ccl project rename {old} {new}`, so that the CLI matches the TUI.

## Functional Requirements
- `Store.Rename(old, new)` renames the folder with `os.Rename`. It returns `ErrInvalidName`, `ErrNotFound`, or `ErrExists`, and changes nothing on an error.
- `ccl project rename` prints `Renamed project {old} to {new}.` In JSON mode it prints `renamed` and `name`.
- The `project` usage line and help pages list `rename`. `tuiBackend` implements the four new `Backend` calls.

## Acceptance Criteria
- [ ] AC-1: Store rename
  - Given a store with project `alpha` and its `remote-control` file
  - When a test renames it to `beta`
  - Then `beta` holds the path and setting, and `alpha` is gone
- [ ] AC-2: Store errors
  - Given a store with `alpha` and `beta`
  - When a test renames `alpha` to `beta`, renames `zz`, and renames to `bad name`
  - Then the errors are `ErrExists`, `ErrNotFound`, and `ErrInvalidName`
- [ ] AC-3: Command
  - Given a stored project `alpha`
  - When a test runs `project rename alpha beta` and the help page
  - Then the output reads `Renamed project alpha to beta.` and the page lists the usage line

## Dependencies
- none
