---
title: "Feature Brief - Sessions match by session id"
summary: "The registry counts a session as running only when its own claude process runs, and ccl install drops the old hub entry."
status: "approved"
version: "0.1.0"
---
# Feature Brief - Sessions match by session id

**Feature ID:** 0000099-sessions-match-by-session-id

## Business Goal

After Terminal restarts, macOS reuses tty names. A stale entry then reads `running` because an unrelated `claude` process holds its old tty. The TUI shows the wrong sessions as live, and `ccl close` on a stale entry could close another session's window.

## Features

| Feature | User Stories | Priority | Wave |
|---------|-------------|----------|------|
| Match by session id | As a `ccl` user, I see a session as running only when its own `claude` process runs, so that a reused tty does not make a stale entry look live | must-have | 1 |
| Drop the hub entry | As a `ccl` user, I run `ccl install` and the old `hub` entry is gone, so that the list shows no session for a removed folder | must-have | 1 |

## Scope Boundaries

### In Scope

- `Registry.judge` checks the entry's session id against the command lines on its tty.
- A registry function that removes entries by repo path.
- `ccl install` removes the entry whose repo path is the old hub folder.
- Tests and component docs for `registry`, `install`, and `cli`.

### Out of Scope

- Any change to the window lookup.
- The `sessions` component's own process match.

### Deferred

- Nothing deferred.

## Acceptance Criteria

- [ ] Two entries share one tty, and `claude --session-id {b}` runs on it. The entry with id `b` reads `running` and the other reads `exited`.
- [ ] An entry with no session id keeps the current rule: any `claude` command line on its tty counts.
- [ ] After `ccl install`, a registry that held a `hub` entry for the old hub folder holds none.

## Source

Backlog entry 0000097, filed 2026-12-07.
