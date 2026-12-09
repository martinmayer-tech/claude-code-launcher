---
title: "Requirement: REQ-001 - notify setting"
summary: "The projects component owns a notify file, and ccl notify shows and sets it."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-001 - notify setting

**Feature:** 0000109-waiting-sessions-stand-out
**Source:** US-003
**Priority:** must-have

## User Story

As a `ccl` user, I want `ccl notify on` and `ccl notify off` to control the notification. Then I silence it without editing a file.

## Functional Requirements

- The `projects` store reads and writes a `notify` file beside the `motion` file. `Notify()` returns false only when the file holds the text `off`.
- `SetNotify(on)` writes `on` or `off` to the file, atomically and private to the user.
- `ccl notify` prints `notify on` or `notify off`. `ccl notify on` and `ccl notify off` set the file, then print the new state.
- Any other argument, or more than one, returns the usage error `usage: ccl notify [on|off]`.
- `ccl notify --json` prints `{"notify": "on"}` or `{"notify": "off"}`.
- `ccl help notify` shows a page that mirrors the page of `ccl motion`.

## Acceptance Criteria

- [ ] AC-1: a missing file means on
  - Given a store with no `notify` file
  - When `Notify()` runs
  - Then it returns true
- [ ] AC-2: off persists
  - Given a store
  - When `SetNotify(false)` runs
  - Then the file holds `off` and `Notify()` returns false
- [ ] AC-3: the command prints and sets the state
  - Given an empty settings folder
  - When `ccl notify off` runs, then `ccl notify`
  - Then the second command prints `notify off`

## Input Validation

- [ ] Input source: command arguments
- [ ] Allowed pattern: none, `on`, or `off`
- [ ] Failure behaviour: the usage error, with no write
