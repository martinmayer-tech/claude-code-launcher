---
title: "Requirement: REQ-002 - Frame sequences and timers"
summary: "Tick messages advance each character through its frames, and a timer runs only while a character animates."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-002 - Frame sequences and timers

**Skill:** [plan](../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000055-tui-animated-characters
**Source:** US-002
**Priority:** must-have

## User Story

As a launcher user, I see the characters move while a session opens, closes, or fails, so that the screen feels alive.

## Functional Requirements
- An animation tick advances the frame counter. Sleepy Mochi cycles `z`, `zZ`, `zZz`. Dizzy Mochi swaps its `✦` and `✧` sparks. Neko moves one column along a fixed lane for each tick. Hamu cycles its cheeks.
- Happy Mochi blinks. A slow blink timer fires every 3 seconds while a session runs. The blink lasts one animation tick.
- The animation timer is 400 ms. It starts only when a character animates and stops when none does. At most one runs.
- Open plays Neko on the project row until the result arrives. Snapshot and restore play Hamu in the status line until the result arrives. A successful close shows the bye wave on a ghost row for 4 ticks, then removes it.
- A failed action clears its character.

## Acceptance Criteria
- [ ] AC-1: Frame sequence for each state
  - Given a model with a dizzy, a sleepy, and a running session
  - When animation ticks arrive
  - Then the view shows the expected frame at each tick for each state
- [ ] AC-2: No idle timer
  - Given a model with one running session and nothing else animating
  - When the model handles a load
  - Then it schedules the slow blink timer and no animation timer
- [ ] AC-3: The timer stops
  - Given a model whose only animation is a wave with one tick left
  - When the last animation tick arrives
  - Then the model schedules no further animation tick

## Dependencies
- REQ-001
