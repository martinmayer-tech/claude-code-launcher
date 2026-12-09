---
title: "Requirement: REQ-002 - external rows in the cli"
summary: "ccl list, the TUI backend, and ccl close handle external sessions."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-002 - external rows in the cli

**Feature:** 0000111-show-sessions-ccl-did-not-open
**Source:** US-001, US-002, US-003
**Priority:** must-have

## User Story

As a `ccl` user, I want `ccl list` to show the external sessions of my projects. I also want `ccl` to bring one forward and never close it.

## Functional Requirements

- `ccl list` adds a row for each external session whose `cwd` equals a project folder exactly. The row name is `external-{pid}`, and the text row ends with `external`.
- A `cwd` in a subfolder of a project adds no row.
- `ccl list --json` gives each external row `"external": true`. A registry row has no such field.
- `--prune` and the 7-day drop never touch an external row.
- A failure to read the files or the projects adds no row and fails no command.
- `Backend.Sessions` returns the same rows with `External` and `PID` set.
- `Backend.FocusExternal(pid)` finds the tty of the pid with `ps -o tty= -p {pid}`, lists the Terminal windows, and brings forward the window with that tty.
- If no window has that tty, it returns an error that names the session.
- `ccl close external-{pid}` returns `{name} is a session ccl did not open. ccl cannot close it` when no entry holds the name.

## Acceptance Criteria

- [ ] AC-1: only a project folder shows
  - Given live files in a project folder, in another folder, and one whose id the registry holds
  - When `ccl list` runs
  - Then only the first shows, as `external`
- [ ] AC-2: enter finds the window by tty
  - Given an external pid on `ttys004` and a window on `/dev/ttys004`
  - When `FocusExternal` runs
  - Then `Focus` receives that window
- [ ] AC-3: close refuses
  - Given an external name that no entry holds
  - When `ccl close external-{pid}` runs
  - Then it returns the refusal and closes nothing

## Input Validation

- [ ] Input source: a pid from the reader, and the command argument of `ccl close`
- [ ] Allowed pattern: a positive integer pid, and `external-` followed by digits
- [ ] Failure behaviour: an error, with no process or window touched
