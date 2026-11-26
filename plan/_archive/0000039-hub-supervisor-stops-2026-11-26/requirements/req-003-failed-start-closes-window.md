---
title: "Requirement: REQ-003 - A failed start closes its window"
summary: "A failed start closes its window."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-003 - A failed start closes its window

**Skill:** [plan](../skills/ravintio-plan/SKILL.md)
**Feature:** 0000039-hub-supervisor-stops
**Source:** US-003
**Priority:** must-have

## User Story

As a ccl user, I want a failed start to close the window it opened, so that failures leave no windows behind.

## Functional Requirements
- If `Terminal.Open` fails and the terminal lists a new window titled `ccl:hub:...`, `Start` closes it through the terminal interface.
- `Start` returns the original error.
- The supervisor counts the start.

## Acceptance Criteria
- [ ] AC-1: A failed open leaves no window
  - Given a terminal that opens a window and then returns an error
  - When `Start` runs
  - Then it returns that error and the terminal holds no window
- [ ] AC-2: Other windows stay
  - Given an unrelated window that was open before the start
  - When a start fails
  - Then that window stays open

## Dependencies
- None.
