---
title: "Requirement: REQ-003 - Motion off"
summary: "The --no-motion flag and the motion setting show static faces and schedule no tick."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-003 - Motion off

**Skill:** [plan](../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000055-tui-animated-characters
**Source:** US-003
**Priority:** must-have

## User Story

As a launcher user, I turn motion off with `--no-motion` or a `motion` setting, so that the screen stays still.

## Functional Requirements
- `tui.Run` takes a motion flag. With motion off, the model starts no animation or blink timer. The 2-second session refresh stays.
- With motion off, every character shows its first frame.
- `ccl tui --no-motion` and `ccl --no-motion` start the TUI with motion off.
- The `motion` setting turns motion off when it holds `off`. The flag wins over the setting.

## Acceptance Criteria
- [ ] AC-1: No timer with motion off
  - Given a model with motion off and a dizzy, a sleepy, and a running session
  - When the model loads, opens, and closes
  - Then the model schedules no animation or blink timer
- [ ] AC-2: Static faces
  - Given a model with motion off
  - When an animation tick message arrives anyway
  - Then every character still shows its first frame
- [ ] AC-3: The flag reaches the model
  - Given the `ccl tui --no-motion` command with a fake start function
  - When the command runs
  - Then the start function receives motion off

## Dependencies
- REQ-001, REQ-005
