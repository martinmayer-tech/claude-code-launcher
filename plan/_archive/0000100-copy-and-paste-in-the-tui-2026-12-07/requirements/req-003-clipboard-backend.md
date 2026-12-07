---
title: "Requirement: REQ-003 - clipboard backend"
summary: "The Backend interface gains Copy and Paste, and the cli backend runs pbcopy and pbpaste."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-003 - clipboard backend

**Feature:** 0000100-copy-and-paste-in-the-tui
**Source:** US-001, US-002
**Priority:** must-have

## User Story

As a `ccl` user, I want the TUI to reach the macOS clipboard, so that copy and paste work in Terminal.app.

## Functional Requirements

- `Backend` gains `Copy(text string) error` and `Paste() (string, error)`.
- The `cli` backend runs `/usr/bin/pbcopy` with the text on stdin, and `/usr/bin/pbpaste` for a read.
- The backend runs each binary with no shell and builds no argument from the text.
- A non-zero exit returns an error that holds the binary name and its output.
- The `tui` component runs no process.

## Acceptance Criteria

- [ ] AC-1: copy pipes the text to pbcopy
  - Given a stand-in runner
  - When `Copy("abc")` runs
  - Then the runner gets `/usr/bin/pbcopy` with `abc` on stdin
- [ ] AC-2: paste returns the pbpaste output
  - Given a stand-in runner that prints `xyz`
  - When `Paste()` runs
  - Then it returns `xyz`
- [ ] AC-3: a failed binary returns an error
  - Given a stand-in runner that exits non-zero
  - When `Copy` or `Paste` runs
  - Then the error names the binary

## Input Validation

- [ ] Input source: text from the screen or the clipboard
- [ ] Allowed pattern: any text, passed on stdin
- [ ] Failure behaviour: an error string for the status line
