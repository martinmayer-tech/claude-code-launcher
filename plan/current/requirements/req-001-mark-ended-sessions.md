---
title: "Requirement: REQ-001 - Mark the sessions that a restart ended"
summary: "The registry flags each live entry that the last boot ended, and ccl list shows it."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-001 - Mark the sessions that a restart ended

**Feature:** 0000121-reopen-sessions-after-a-restart
**Source:** US-001
**Priority:** must-have

## User Story

As a developer, I want `ccl` to mark the sessions that a restart ended, so that I know what to reopen.

## Functional Requirements
- `Reconcile` sets `endedAtRestart` when an entry moves from `running`, `waiting`, or `window-lost` to `exited`, and its old `updatedAt` is before the boot time.
- The registry reads the boot time with `sysctl -n kern.boottime` behind an interface. A failed read marks nothing.
- An entry that turns live again loses the flag.
- `ccl list` shows `exited (restart)`, and `--json` adds `"endedAtRestart": true`.

## Acceptance Criteria
- [ ] AC-1: Only a session older than the boot gets the flag
  - Given two live entries with a fake boot time between their `updatedAt` values
  - When both windows close and `Reconcile` runs
  - Then only the older entry has `endedAtRestart`
- [ ] AC-2: Nothing else marks a session
  - Given a boot time read that fails, or a session that `ccl close` ends
  - When the entry turns `exited`
  - Then it has no flag
- [ ] AC-3: The list shows the flag
  - Given a flagged entry
  - When the developer runs `ccl list` and `ccl list --json`
  - Then the text reads `exited (restart)` and the JSON holds `"endedAtRestart": true`

## Dependencies
- `registry` and `cli`
