---
title: "Requirement: REQ-005 - The motion setting"
summary: "The projects store reads and writes the motion file, and ccl motion changes it."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-005 - The motion setting

**Skill:** [plan](../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000055-tui-animated-characters
**Source:** US-003
**Priority:** must-have

## User Story

As a launcher user, I turn motion off with `--no-motion` or a `motion` setting, so that the screen stays still.

## Functional Requirements
- The `projects` store reads `motion` in the folder that holds `projects/`. The text `off` means off. A missing file or any other text means on.
- `Store.SetMotion` writes `on` or `off` and keeps the file private to the user.
- `ccl motion` prints the setting. `ccl motion on` and `ccl motion off` write it. Any other argument fails with a usage error.
- The file sits outside every project folder, so no project name collides with it.

## Acceptance Criteria
- [ ] AC-1: Default and persistence
  - Given a temporary data folder with no motion file
  - When the store reads the setting, sets it off, and reads it with a new handle
  - Then the first read is on and the second read is off
- [ ] AC-2: The command writes the file
  - Given a temporary data folder
  - When `ccl motion off` runs and then `ccl motion`
  - Then the second command prints off
- [ ] AC-3: A bad argument fails
  - Given the `ccl motion maybe` command
  - When the command runs
  - Then it fails with a usage error and writes no file

## Dependencies
- Step 1 of initiative 0000041 (the `projects` store)
