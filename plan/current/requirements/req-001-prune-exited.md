---
title: "Requirement: REQ-001 - prune exited"
summary: "The sessions component removes exited entries, and ccl list prunes and drops them."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-001 - prune exited

**Feature:** 0000110-clear-exited-sessions
**Source:** US-001, US-003
**Priority:** must-have

## User Story

As a `ccl` user, I want `ccl list --prune` to remove every exited session, and `ccl list` to drop old ones. Then the list holds only sessions that matter.

## Functional Requirements

- `sessions.PruneExited(reg, entries, olderThan, now)` removes each entry with status `exited` through `Registry.Remove`. With `olderThan` above 0, it removes only entries whose `updatedAt` is more than `olderThan` before `now`. It returns the removed names in list order.
- It removes no entry of another status.
- `ccl list` drops each exited entry older than 7 days before it prints.
- `ccl list --prune` removes every exited entry, prints `pruned {name}` for each, then prints the list. With `--json`, the object also holds `"pruned": [names]`.
- Any other argument returns the usage error `usage: ccl list [--json] [--prune]`.

## Acceptance Criteria

- [ ] AC-1: list drops only old exited entries
  - Given a registry with an exited entry 8 days old, an exited entry 1 day old, and a running entry
  - When `ccl list` runs
  - Then the registry holds the last two
- [ ] AC-2: prune removes every exited entry
  - Given the same registry
  - When `ccl list --prune` runs
  - Then only the running entry remains and the output names the two removed entries
- [ ] AC-3: other statuses stay
  - Given entries that read `waiting`, `window-lost`, and `unknown`
  - When `ccl list --prune` runs
  - Then all three remain

## Input Validation

- [ ] Input source: command arguments
- [ ] Allowed pattern: none, or `--prune`
- [ ] Failure behaviour: the usage error, with no removal
