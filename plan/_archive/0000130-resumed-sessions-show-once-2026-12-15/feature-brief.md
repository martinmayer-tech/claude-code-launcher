---
title: "Feature Brief - Resumed sessions show once"
summary: "A session that the human resumes inside a ccl window shows as one row with the current session id."
status: "approved"
version: "0.1.0"
---
# Feature Brief - Resumed sessions show once

**Feature ID:** 0000130-resumed-sessions-show-once

## Business Goal

A human opens a session with ccl and then resumes another conversation inside it. ccl lists two running rows for the one Claude process. One row is the ccl entry. The other is an external session from the session file that names the new id. The list must show one row, and that row must follow the current conversation.

## Features

| Feature | User Stories | Priority | Wave |
|---------|-------------|----------|------|
| Match by process | As a user, I resume a conversation inside a ccl window, so that `ccl list` shows one row | must-have | 1 |
| Follow the session id | As a user, I resume inside a ccl window, so that status, waiting time, and `ccl resume` use the current conversation | must-have | 1 |

## Stack

Go, standard library only. The `registry` component changes. CI runs on `macos-latest`.

## Scope Boundaries

### In Scope

- `External` hides a session file whose process runs on the tty of a live ccl entry
- `Reconcile` keeps such an entry live and stores the session id from the file
- A new probe of one pid, which returns its tty and command line

### Out of Scope

- A new key in `sessions.json`
- The `ccl resume` command line, which still passes the stored id
- Any TUI change

### Deferred

- Nothing deferred

## Acceptance Criteria

- [ ] With one entry for session `X` and a session file for the same pid that names `Y`, `External` returns no session.
- [ ] `Reconcile` stores `Y` in that entry and keeps it running.
- [ ] A session file for a pid on no entry's tty still shows as external.
- [ ] After a resume inside a ccl window, `ccl list` shows one row for the process, with the new session id.
