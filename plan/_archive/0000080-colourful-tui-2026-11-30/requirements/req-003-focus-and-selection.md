---
title: "Requirement: REQ-003 - Focus borders and highlight bar"
summary: "The focused pane takes an accent border, and the selected row takes a full-width bar."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-003 - Focus borders and highlight bar

**Skill:** [plan](../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000080-colourful-tui
**Source:** US-003, US-004
**Priority:** must-have

## User Story

As a launcher user, I see the focused pane and the selected row, so that I know where my keys act.

## Functional Requirements
- The focused pane border takes the accent colour. The other pane border takes the muted colour.
- The past and help views draw their border in the accent colour.
- The selected row draws a bar of the pane's inner width in the highlight colours.
- The bar keeps its colour after the reset codes of a face and a badge.

## Acceptance Criteria
- [ ] AC-1: Border colours
  - Given a model that focuses the projects pane
  - When a test reads the border codes of both panes
  - Then the left border holds the accent colour and the right border holds the muted colour
- [ ] AC-2: Bar width
  - Given a model with a selected project row
  - When a test measures the row
  - Then the row fills the inner width of its pane
- [ ] AC-3: Bar after a face
  - Given a selected session row with a face and a badge
  - When a test reads the codes after the face
  - Then the bar sets its background again after each reset

## Dependencies
- REQ-001 (the theme)
