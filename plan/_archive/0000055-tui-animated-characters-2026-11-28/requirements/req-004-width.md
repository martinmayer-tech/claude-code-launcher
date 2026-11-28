---
title: "Requirement: REQ-004 - Equal frame widths"
summary: "Every frame of a character renders at one column width."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-004 - Equal frame widths

**Skill:** [plan](../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000055-tui-animated-characters
**Source:** US-004
**Priority:** must-have

## User Story

As a launcher user, I see every frame of a character at the same width, so that the rows don't jump.

## Functional Requirements
- Each character pads its frames with trailing spaces to the width of its widest frame.
- A test measures every frame with `go-runewidth` under a non-East-Asian condition.
- If a glyph measures differently from `lipgloss.Width`, the author swaps the glyph for one that keeps the width.

## Acceptance Criteria
- [ ] AC-1: One width for each character
  - Given each character in the cast
  - When the test measures every frame with `go-runewidth`
  - Then all frames of that character have the same width
- [ ] AC-2: Neko's lane keeps its width
  - Given Neko on every position of the lane
  - When the test measures each frame
  - Then every frame has the same width

## Dependencies
- REQ-001
