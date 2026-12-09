---
title: "Requirement: REQ-001 - terminal focus"
summary: "The terminal component brings a window to the front through a fixed AppleScript file."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-001 - terminal focus

**Feature:** 0000108-enter-brings-a-live-session-forward
**Source:** US-001
**Priority:** must-have

## User Story

As a `ccl` user, I want `ccl` to bring one Terminal window forward, so that I reach a live session in one key press.

## Functional Requirements

- The `terminal` component gains a `Focuser` interface with `Focus(ctx, Window) error`. `AppleScript` and `Fake` implement it.
- `scripts/focus.applescript` is a fixed file. It takes the window id through argv, finds the window by id as `close.applescript` does, sets its index to 1, and activates Terminal.
- `AppleScript.Focus` checks the window id with `checkWindowID` before it runs the script.
- A missing window returns an error.
- `Fake.Focus` records the window id and returns `ErrWindowNotFound` for an unknown window.

## Acceptance Criteria

- [ ] AC-1: focus runs the fixed script with the window id
  - Given a stand-in runner
  - When `Focus` runs for window `42`
  - Then the runner gets `focus.applescript` with `42` as its only argument
- [ ] AC-2: a bad id never reaches the script
  - Given a window id that is not a number
  - When `Focus` runs
  - Then it returns an error and the runner gets no call
- [ ] AC-3: the fake records the window
  - Given a fake with one open window
  - When `Focus` runs for that window and for an unknown one
  - Then the fake records the first and returns `ErrWindowNotFound` for the second

## Input Validation

- [ ] Input source: the window id from the registry entry
- [ ] Allowed pattern: digits only, checked by `checkWindowID`
- [ ] Failure behaviour: an error string for the status line
