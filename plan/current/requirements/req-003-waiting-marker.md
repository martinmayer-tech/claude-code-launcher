---
title: "Requirement: REQ-003 - waiting marker"
summary: "A project row with a waiting session shows a marker and a count, and the footer shows the total."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-003 - waiting marker

**Feature:** 0000109-waiting-sessions-stand-out
**Source:** US-001
**Priority:** must-have

## User Story

As a `ccl` user, I want waiting sessions marked on the project list and in the footer. Then I see them without opening each project.

## Functional Requirements

- A project row with `n` waiting sessions in its folder shows `! n` before the session count, in the waiting tone.
- A project row with no waiting session shows no marker.
- When the total of waiting sessions is above 0, the footer ends with `{n} waiting`. At 0, the footer shows no such text.
- The footer drops key hints before it drops the total, and it keeps the last two keys.
- A window of 80 columns or more and a narrower window both show the marker and the footer total.

## Acceptance Criteria

- [ ] AC-1: the row shows the marker and count
  - Given two waiting sessions in the folder of project `alpha`
  - When the screen draws
  - Then the row of `alpha` holds `! 2`
- [ ] AC-2: the footer shows the total
  - Given three waiting sessions in all
  - When the screen draws
  - Then the footer holds `3 waiting`
- [ ] AC-3: no waiting session shows nothing
  - Given only running sessions
  - When the screen draws
  - Then no row holds `!` and the footer holds no `waiting`

## Input Validation

- [ ] Input source: the session list from the backend
- [ ] Allowed pattern: the status `waiting`
- [ ] Failure behaviour: not applicable, the view draws nothing extra
