---
title: "Requirement: REQ-003 - One hub"
summary: "A second ccl hub start opens no second hub while the first runs."
status: "active"
version: "0.6.0"
---
# Requirement: REQ-003 - One hub

**Skill:** [plan](../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000020-hub-session
**Source:** US-003
**Priority:** must-have

## User Story

As an operator, I run `ccl hub start` twice, so that the second call opens no second hub.

## Functional Requirements
- `Start` looks for the entry with `hub: true`. If its tty runs a `claude` process, `Start` opens no window and reports `alreadyRunning: true`.
- A tty counts as running when its process list holds a `claude` command. The first word names `claude`, or `node` runs a `claude-code` script.
- If two starts race, `Registry.Add` fails for the second. The second closes its window and reports `alreadyRunning: true`.

## Acceptance Criteria
- [ ] AC-1: Second call opens nothing
  - Given a running hub entry whose tty holds `claude`
  - When `Start` runs again
  - Then the fake terminal opens no new window and the result reports `alreadyRunning`
- [ ] AC-2: One entry after two calls
  - Given an empty registry and a process list that reports `claude` after the first open
  - When `Start` runs twice
  - Then the registry holds exactly one entry flagged `hub`
- [ ] AC-3: Race loser closes its window
  - Given an `Add` that returns `ErrExists`
  - When `Start` runs
  - Then the fake terminal holds no open window and the result reports `alreadyRunning`

## Dependencies
- REQ-002.

## Input Validation

- [ ] Input source: none. The values come from the registry and the process list.
- [ ] Allowed character pattern: not applicable
- [ ] maximum length: not applicable
- [ ] Failure behaviour: return the process list error
- [ ] Logging policy: none
