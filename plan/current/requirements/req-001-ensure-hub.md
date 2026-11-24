---
title: "Requirement: REQ-001 - Ensure the hub"
summary: "ccl hub ensure reopens a missing hub once and opens nothing when the hub runs."
status: "active"
version: "0.11.0"
---
# Requirement: REQ-001 - Ensure the hub

**Skill:** [plan](../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000022-hub-supervisor
**Source:** US-001
**Priority:** must-have

## User Story

As a phone user, I want a missing hub to reopen, so that the phone keeps its way in.

## Functional Requirements
- `Starter.Running` reads the registry. It reports true only when an entry carries the hub flag, has a tty, and the tty runs a `claude` process.
- `Start` calls `Running` through the same code, so the two never disagree.
- `Supervisor.Ensure` opens nothing when `Running` reports true. It reports the action `running`.
- When `Running` reports false, `Ensure` calls `Start` once. It reports the action `started`, and the result holds the session id and window id.
- `ccl hub ensure` takes no other argument. Any other argument exits 2 with the usage line.
- `ccl hub ensure --json` prints the action, the reason, and the session id.

## Acceptance Criteria
- [ ] AC-1: A missing hub reopens once
  - Given a registry with no hub entry, or a hub entry whose tty runs no `claude`
  - When `Ensure` runs
  - Then the fake terminal opens one window and the result reports `started`
- [ ] AC-2: A running hub opens nothing
  - Given a hub entry whose tty runs `claude`
  - When `Ensure` runs
  - Then the fake terminal opens no window and the result reports `running`
- [ ] AC-3: The command wires the check
  - Given a stub hub and `ccl hub ensure`, with and without an extra argument
  - When the command runs
  - Then the plain call prints the action and the extra argument exits 2

## Dependencies
- None.

## Input Validation

- [ ] Input source: the command-line subcommand
- [ ] Allowed character pattern: the single word `ensure` and the `--json` flag
- [ ] maximum length: not applicable
- [ ] Failure behaviour: exit 2 for any other word
- [ ] Logging policy: the error text repeats the rejected word once, quoted
