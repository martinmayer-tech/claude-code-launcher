---
title: "Requirement: REQ-001 - Update key and Piyo"
summary: "The TUI starts ccl update from a key, and Piyo plays while the job runs and after it ends."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-001 - Update key and Piyo

**Skill:** [plan](../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000066-tui-piyo-and-waiting
**Source:** US-001
**Priority:** must-have

## User Story

As a launcher user, I press `u` in the TUI and confirm, so that Claude Code upgrades and every session reopens. I stay on the screen.

## Functional Requirements
- `Backend` gains `Update() (string, error)` and `UpdateStatus() (UpdateState, error)`. The `cli` component implements them over the update job and `update.json`.
- Key `u` asks for confirmation in the status line. A second `u` calls `Update`. Any other key cancels.
- The model polls `UpdateStatus` on each refresh tick while its own update runs.
- Piyo `( ◯ )` leads the status line while the job runs. Piyo `( •ө• )` plays for four animation ticks after the job ends.
- With motion off, Piyo stays on the first frame and no animation timer runs.
- Each Piyo frame has one column width, as `go-runewidth` measures it.

## Acceptance Criteria
- [ ] AC-1: Update key and Piyo frames
  - Given a model with a fake backend
  - When a test sends `u`, then `u`, then a finished `UpdateStatus`
  - Then the fake backend received `Update` once, and the screen showed `( ◯ )` and then `( •ө• )`
- [ ] AC-2: Cancel
  - Given a pending confirmation
  - When a test sends any other key
  - Then the fake backend received no `Update`
- [ ] AC-3: Frame width
  - Given each Piyo frame
  - When a test measures it with `go-runewidth`
  - Then every frame has the same width

## Dependencies
- none
