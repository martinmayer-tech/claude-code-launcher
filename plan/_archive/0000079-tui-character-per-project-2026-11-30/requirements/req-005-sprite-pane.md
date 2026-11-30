---
title: "Requirement: REQ-005 - Sprite in the right pane"
summary: "The right pane shows the selected session's sprite above its details."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-005 - Sprite in the right pane

**Skill:** [plan](../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000079-tui-character-per-project
**Source:** US-004
**Priority:** must-have

## User Story

As a launcher user, I see the selected session's character as a sprite in the right pane.

## Functional Requirements
- The right pane shows one sprite above the details. Its pose follows the status, the burst, or the transition of the session under the cursor.
- While Hamu stores or restores, or Piyo updates or hatches, the pane shows that sprite instead.
- The pane shows no sprite with no session under the cursor, below 24 rows or 80 columns, or before the first size message.
- The session rows keep the one-line face, and mouse clicks still hit the right row.

## Acceptance Criteria
- [ ] AC-1: Sprite shows
  - Given a window of 100 columns and 30 rows with a running session selected
  - When a test reads the screen
  - Then the right pane shows the happy Mochi sprite above the folder line
- [ ] AC-2: Sprite hides
  - Given a window of 100 by 23 and one of 79 by 30
  - When a test reads each screen
  - Then neither screen shows a sprite
- [ ] AC-3: Click still hits
  - Given a window of 100 by 30 with a sprite shown
  - When a test clicks the second session row
  - Then the cursor moves to that session

## Dependencies
- none
