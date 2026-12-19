---
title: "Feature Brief - Close skips a reused tty"
summary: "ccl close no longer closes an unrelated shell window that holds the old tty of an exited session."
status: "approved"
version: "0.1.0"
---
# Feature Brief - Close skips a reused tty

**Feature ID:** 0000132-close-skips-a-reused-tty

## Business Goal

macOS reuses tty names after a reboot. `Closer.Close` finds the window of a registry entry by its tty first. An exited entry keeps its old tty. If a new window that holds only a shell has that tty, `ccl close {name}` closes it and the user loses the shell.

## Features

| Feature | User Stories | Priority | Wave |
|---------|-------------|----------|------|
| Skip the tty lookup for an exited row | As a developer, I run `ccl close` on an exited row, so that no unrelated shell window closes | must-have | 1 |

## Stack

Go, the standard library, `go test`. CI runs on GitHub Actions.

## Scope Boundaries

### In Scope

- For an entry that reads `exited`, `findWindow` skips the match by tty. It still matches by window id when the title names the session.

### Out of Scope

- The tty check in `verify`.
- Any change to how `ccl list` or the registry marks a row.

### Deferred

- Nothing deferred.

## Acceptance Criteria

- [ ] A test where a shell window reuses an exited row's tty leaves that window open after `ccl close`.
- [ ] A row that reads `running` still finds its window by tty.
- [ ] An exited row whose window id and title still match still closes that window.

## Source

Backlog entry 0000126, filed 2026-12-10 from feature 0000121. The initiative chart row for step 3 pre-approves the fix: for a row that reads `exited`, skip the window lookup by tty. Use the window id, then the title, as now.
