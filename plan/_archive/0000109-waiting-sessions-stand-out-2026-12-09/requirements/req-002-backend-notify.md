---
title: "Requirement: REQ-002 - backend notify"
summary: "The Backend gains NotifyEnabled and Notify, and the cli backend sends the notification with osascript."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-002 - backend notify

**Feature:** 0000109-waiting-sessions-stand-out
**Source:** US-002
**Priority:** must-have

## User Story

As a `ccl` user, I want the TUI to send a macOS notification through the backend. Then the `tui` component runs no process.

## Functional Requirements

- `tui.Backend` gains `NotifyEnabled() bool` and `Notify(title, text string) error`.
- The `cli` backend implements `NotifyEnabled` by reading the `notify` setting on each call. A store that cannot be read returns true.
- The `cli` backend implements `Notify` by running `/usr/bin/osascript` with a fixed script that uses `on run argv`. The title and text pass as arguments, and the script source holds no value from the caller.
- The run goes through a package variable, so tests swap it and never start `osascript`.
- A failed run returns an error that names the failure.

## Acceptance Criteria

- [ ] AC-1: the text reaches argv
  - Given a swapped runner
  - When `Notify("ccl", "Session a waits")` runs
  - Then the runner receives `/usr/bin/osascript` and the title and text as the last two arguments, and the script holds neither
- [ ] AC-2: the setting gates the call
  - Given a settings folder whose `notify` file holds `off`
  - When `NotifyEnabled()` runs
  - Then it returns false
- [ ] AC-3: a failure returns an error
  - Given a runner that fails
  - When `Notify` runs
  - Then it returns an error

## Input Validation

- [ ] Input source: session and project names from the registry and the store
- [ ] Allowed pattern: any text, passed through argv only
- [ ] Failure behaviour: an error for the status line
