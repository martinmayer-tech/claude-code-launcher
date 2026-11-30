---
title: "Requirement: REQ-001 - Palette with dark and light variants"
summary: "One theme file holds every colour in a dark and a light variant."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-001 - Palette with dark and light variants

**Skill:** [plan](../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000080-colourful-tui
**Source:** US-001
**Priority:** must-have

## User Story

As a launcher user, I see one palette that fits my terminal, so that every part of the screen reads well.

## Functional Requirements
- One theme file in `src/tui` holds every colour of the TUI, including the character colours.
- Each colour has a dark and a light variant.
- The model starts with the dark variant and switches when the terminal reports a light background.

## Acceptance Criteria
- [ ] AC-1: Colours in one place
  - Given the `src/tui` source files other than the theme file and the tests
  - When a test scans them for `lipgloss.Color(`
  - Then none of them holds a colour literal
- [ ] AC-2: Light variant
  - Given a model with the dark theme
  - When a test sends a `tea.BackgroundColorMsg` for a light background
  - Then the model holds the light theme and draws a character in its light colour
- [ ] AC-3: Dark default
  - Given a new model that has received no background answer
  - When a test reads its theme
  - Then it is the dark theme

## Dependencies
- none
