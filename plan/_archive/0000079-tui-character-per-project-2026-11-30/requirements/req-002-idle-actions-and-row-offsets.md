---
title: "Requirement: REQ-002 - Idle actions and row offsets"
summary: "A running row plays a random idle action, and each row moves on its own offset."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-002 - Idle actions and row offsets

**Skill:** [plan](../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000079-tui-character-per-project
**Source:** US-001, US-003
**Priority:** must-have

## User Story

As a launcher user, I see a character yawn or stretch now and then, and I see the rows move out of step.

## Functional Requirements
- Each blink timer firing starts a burst of the animation timer. The burst plays one action from the set of blink, bounce, glance, yawn, and stretch.
- A hash of the session name and the beat count picks the action. A hash of the name also delays the start of the action by 0 or 1 tick.
- Sleepy and dizzy Mochi end each loop cycle with an idle action. A hash of the name and the cycle picks it. The loop starts at an offset from the name.
- The animation timer stops when the burst ends, and with motion off no timer runs.

## Acceptance Criteria
- [ ] AC-1: Rows differ
  - Given two running sessions with different names
  - When a test fires the blink timer for each beat of a fixed series
  - Then the two rows show different frames on at least one tick
- [ ] AC-2: Burst ends
  - Given a running session after a blink
  - When a test ticks the animation timer until the burst ends
  - Then the face returns to the first frame and no animation timer remains
- [ ] AC-3: Motion off
  - Given a model with motion off
  - When a test fires the blink timer
  - Then no timer starts and no face changes

## Dependencies
- none
