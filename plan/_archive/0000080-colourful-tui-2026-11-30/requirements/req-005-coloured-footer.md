---
title: "Requirement: REQ-005 - Coloured footer"
summary: "The footer draws key names in the accent colour and labels muted."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-005 - Coloured footer

**Skill:** [plan](../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000080-colourful-tui
**Source:** US-006
**Priority:** should-have

## User Story

As a launcher user, I see key names in the accent colour and their labels muted, so that I find a key fast.

## Functional Requirements
- The footer draws each key name in the accent colour.
- The footer draws each label in the muted colour.
- The footer help rebuilds with the light theme when the background answer arrives.

## Acceptance Criteria
- [ ] AC-1: Footer colours
  - Given a model with the dark theme
  - When a test reads the footer codes
  - Then the key name holds the accent colour and the label holds the muted colour
- [ ] AC-2: Light footer
  - Given a model that received a light background answer
  - When a test reads the footer codes
  - Then the key name holds the light accent colour
- [ ] AC-3: Width
  - Given a window of 80 columns
  - When a test measures the footer
  - Then it fits in 80 columns, as before

## Dependencies
- REQ-001 (the theme)
