---
title: "Requirement: REQ-003 - Status transitions"
summary: "A status change plays a short transition on the session row."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-003 - Status transitions

**Skill:** [plan](../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000079-tui-character-per-project
**Source:** US-002
**Priority:** must-have

## User Story

As a launcher user, I see Mochi fall asleep when a session starts waiting, wake when it runs again, and wave when it exits.

## Functional Requirements
- The model keeps the last status of each session. A refresh that changes it starts a transition on that row.
- Running to waiting plays falling asleep. Waiting to running plays waking. Any change to exited plays the wave.
- The first load, an unchanged status, and motion off start no transition.
- A transition lasts a fixed number of animation ticks and then the row shows its new status face.

## Acceptance Criteria
- [ ] AC-1: Falling asleep
  - Given a running session
  - When a test sends a refresh that holds the session as waiting and ticks the animation timer
  - Then the row shows the falling-asleep frames in order, then sleepy Mochi
- [ ] AC-2: Waking
  - Given a waiting session
  - When a test sends a refresh that holds the session as running
  - Then the row shows the waking frames in order, then happy Mochi
- [ ] AC-3: Exit wave
  - Given a running session
  - When a test sends a refresh that holds the session as exited
  - Then the row shows the wave frames in order, then the exited face

## Dependencies
- none
