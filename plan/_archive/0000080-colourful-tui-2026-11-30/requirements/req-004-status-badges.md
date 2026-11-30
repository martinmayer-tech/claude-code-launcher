---
title: "Requirement: REQ-004 - Status badges"
summary: "Each session status draws as a coloured badge."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-004 - Status badges

**Skill:** [plan](../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000080-colourful-tui
**Source:** US-005
**Priority:** must-have

## User Story

As a launcher user, I read each session status from a coloured badge, so that I spot a waiting session fast.

## Functional Requirements
- `running` draws green, `waiting` amber, and `exited` grey. Any other status draws muted.
- A badge is the status word with one space of padding on each side.
- The badge keeps the status text in the row.

## Acceptance Criteria
- [ ] AC-1: Three badges
  - Given a model with a running, a waiting, and an exited session
  - When a test reads the three rows
  - Then each row holds its status word in its own colour
- [ ] AC-2: Other status
  - Given a session with the status `window-lost`
  - When a test reads its row
  - Then the badge draws muted and holds the word
- [ ] AC-3: Row text
  - Given the plain text of a row
  - When a test strips the codes
  - Then the row holds the name and the status word

## Dependencies
- none
