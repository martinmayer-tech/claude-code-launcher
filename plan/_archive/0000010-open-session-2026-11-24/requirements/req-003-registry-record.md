---
title: "Requirement: REQ-003 - Registry record"
summary: "Each opened session lands in the registry as a running entry, and a failed write leaves no window."
status: "active"
version: "0.6.0"
---
# Requirement: REQ-003 - Registry record

**Skill:** [plan](../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000010-open-session
**Source:** US-003
**Priority:** must-have

## User Story

As an operator, I open a session, so that `sessions.json` records it for later commands.

## Functional Requirements
- After the window opens, `Open` calls `Registry.Add` with the name, repo path, session id, window id, tty, and status `running`. The hub flag stays false.
- If `Registry.Add` fails for any reason, `Open` closes the window and returns the error.
- `sessions` writes the registry only through its API.

## Acceptance Criteria
- [ ] AC-1: Running entry
  - Given a fake terminal and an empty registry
  - When `ccl open {repo}` succeeds
  - Then the registry holds one entry with status `running`, the repo path, the session id, and the window id
- [ ] AC-2: Failed write closes the window
  - Given a registry that fails on `Add`
  - When `Open` runs
  - Then the fake terminal holds no open window and `Open` returns the error

## Dependencies
- REQ-001 and REQ-002.

## Input Validation

- [ ] Input source: none. Values come from REQ-001 and REQ-002 after they pass.
- [ ] Allowed character pattern: not applicable
- [ ] maximum length: not applicable
- [ ] Failure behaviour: return the registry error
- [ ] Logging policy: none
