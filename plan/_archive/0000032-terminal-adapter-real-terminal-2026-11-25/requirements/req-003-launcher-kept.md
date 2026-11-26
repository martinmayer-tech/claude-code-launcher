---
title: "Requirement: REQ-003 - Launcher kept after a failed probe"
summary: "Launcher kept after a failed probe."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-003 - Launcher kept after a failed probe

**Skill:** [plan](../skills/ravintio-plan/SKILL.md)
**Feature:** 0000032-terminal-adapter-real-terminal
**Source:** US-003
**Priority:** must-have

## User Story

As a ccl user, I run a failed probe, so that Terminal can still start the launcher script.

## Functional Requirements
- `Open` keeps the launcher after an output parse failure or a timeout.
- `Open` removes the launcher when osascript fails before it can open a window.
- `Close` removes the launcher by the title uuid.

## Acceptance Criteria
- [ ] AC-1: Parse failure keeps the launcher
  - Given a runner that returns malformed output
  - When `Open` fails
  - Then the launcher file still exists
- [ ] AC-2: Timeout keeps the launcher
  - Given a runner that times out
  - When `Open` fails with `ErrTimeout`
  - Then the launcher file still exists

## Dependencies
- None.
