---
title: "Requirement: REQ-004 - Sprites"
summary: "Each character state has a multi-line sprite with its own pose and face."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-004 - Sprites

**Skill:** [plan](../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000079-tui-character-per-project
**Source:** US-004
**Priority:** must-have

## User Story

As a launcher user, I see each character as a larger, more expressive sprite.

## Functional Requirements
- Every pose of happy, sleepy, dizzy, and exited Mochi, Hamu, Piyo, and the wave has a sprite of 5 lines and 15 columns or fewer.
- Each state has its own pose and face. The sprites animate the ears, arms, eyes, and mouth.
- Every line of every sprite frame has one column width, and every frame of a sprite has the same number of lines.
- Sprites use ASCII and glyphs that the faces already use.

## Acceptance Criteria
- [ ] AC-1: Sprite shape
  - Given every sprite frame of the cast
  - When a test measures each line with `go-runewidth` and `lipgloss.Width`
  - Then every line has one width and every frame has the same line count
- [ ] AC-2: Distinct poses
  - Given the four Mochi states
  - When a test compares the first sprite frame of each
  - Then no two are equal
- [ ] AC-3: Moving parts
  - Given happy Mochi
  - When a test compares the frames of its loop and its actions
  - Then the ears, arms, eyes, or mouth lines differ between frames

## Dependencies
- none
