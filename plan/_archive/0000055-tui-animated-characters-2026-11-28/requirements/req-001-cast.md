---
title: "Requirement: REQ-001 - The cast and its state mapping"
summary: "Each session row shows one character that matches its status."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-001 - The cast and its state mapping

**Skill:** [plan](../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000055-tui-animated-characters
**Source:** US-001
**Priority:** must-have

## User Story

As a launcher user, I see a character beside each session that shows its state, so that I read the state at a glance.

## Functional Requirements
- The `tui` package holds the cast as frame lists in `characters.go`: happy, sleepy, and dizzy Mochi, Neko, Hamu, and the bye wave.
- A `running` session shows happy Mochi. A `window-lost` or `unknown` session shows dizzy Mochi. An `exited` session shows sleepy Mochi.
- A character shows in a fixed-width column before the session name.
- With no session, no character shows.

## Acceptance Criteria
- [ ] AC-1: Status picks the character
  - Given a fake backend with one session of each status
  - When the model renders
  - Then each row holds the first frame of the character for its status
- [ ] AC-2: Empty list
  - Given a fake backend with no session
  - When the model renders
  - Then no character frame shows

## Dependencies
- Step 4 of initiative 0000041 (the `tui` component)
