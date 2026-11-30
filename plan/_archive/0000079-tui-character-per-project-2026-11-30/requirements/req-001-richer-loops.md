---
title: "Requirement: REQ-001 - Richer loops and action frames"
summary: "Each character loop gains frames, and every frame keeps its first frame's width."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-001 - Richer loops and action frames

**Skill:** [plan](../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000079-tui-character-per-project
**Source:** US-001, US-005
**Priority:** must-have

## User Story

As a launcher user, I see each character blink, glance, and bounce, so that the rows feel alive.

## Functional Requirements
- Happy, sleepy, and dizzy Mochi, Hamu store and free, Piyo egg and chick, and the wave each hold more frames than before.
- Every face frame has the column width of the first frame of its character, as `go-runewidth` measures it.
- The first frame of each character stays its static face.

## Acceptance Criteria
- [ ] AC-1: Frame width
  - Given every character in the cast
  - When a test measures every frame with `go-runewidth`
  - Then every frame has the width of its first frame
- [ ] AC-2: More frames
  - Given the cast before and after the step
  - When a test counts the frames of each character
  - Then each of Mochi, Hamu, Piyo, and the wave has at least one loop of 4 frames or more
- [ ] AC-3: Static first frame
  - Given a model with motion off
  - When a test reads the screen
  - Then each row shows the first frame of its character

## Dependencies
- none
