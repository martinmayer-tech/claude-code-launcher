---
title: "Requirement: REQ-006 - Plain output with NO_COLOR"
summary: "With NO_COLOR set, the screen holds no colour code and keeps its layout."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-006 - Plain output with NO_COLOR

**Skill:** [plan](../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000080-colourful-tui
**Source:** US-007
**Priority:** must-have

## User Story

As a launcher user with `NO_COLOR` set, I see no colour and the same layout, so that the TUI follows my setting.

## Functional Requirements
- `New` reads `NO_COLOR`. Any non-empty value turns on plain mode.
- In plain mode the screen text holds no colour code. Bold and reverse stay.
- The plain screen has the same lines and widths as the coloured screen once both lose their codes.

## Acceptance Criteria
- [ ] AC-1: No colour codes
  - Given a model built with plain mode on and sessions in each status
  - When a test scans the screen for colour codes
  - Then it finds none
- [ ] AC-2: Same layout
  - Given the same model with plain mode off
  - When a test strips the codes from both screens
  - Then the two texts are equal
- [ ] AC-3: Selection
  - Given a plain model with a selected row
  - When a test reads the row
  - Then the row holds the reverse code and the `> ` marker

## Dependencies
- REQ-001 (the theme)
