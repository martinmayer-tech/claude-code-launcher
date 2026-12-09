---
title: "Requirement: REQ-002 - backend forget"
summary: "The TUI removes exited entries through two backend calls."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-002 - backend forget

**Feature:** 0000110-clear-exited-sessions
**Source:** US-002, US-003
**Priority:** must-have

## User Story

As a `ccl` user, I want the TUI to remove entries through the backend. Then the `tui` component holds no registry code.

## Functional Requirements

- `tui.Backend` gains `DropOld() error` and `Forget(name string) (string, error)`.
- The `cli` backend implements `DropOld` with `sessions.PruneExited` and a 7-day limit over the reconciled entries.
- The `cli` backend implements `Forget` with `Registry.Remove` for an entry that reads `exited`. For any other status it returns an error and removes nothing. It returns the line `removed {name}`.

## Acceptance Criteria

- [ ] AC-1: drop removes old exited entries
  - Given a registry with an exited entry 8 days old and a running entry
  - When `DropOld` runs
  - Then only the running entry remains
- [ ] AC-2: forget removes one exited entry
  - Given an exited entry and a running entry
  - When `Forget` runs on the exited name
  - Then only the running entry remains
- [ ] AC-3: forget refuses a live entry
  - Given a running entry
  - When `Forget` runs on its name
  - Then it returns an error and the entry remains

## Input Validation

- [ ] Input source: a session name from the TUI
- [ ] Allowed pattern: the name of a registry entry
- [ ] Failure behaviour: an error for the status line
