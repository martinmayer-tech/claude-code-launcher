---
title: "Feature Brief - Reopen sessions after a restart"
summary: "Marks the sessions that a crash or reboot ended and reopens them with one key."
status: "approved"
version: "0.1.0"
---
# Feature Brief - Reopen sessions after a restart

**Feature ID:** 0000121-reopen-sessions-after-a-restart

## Business Goal

A crash or forced reboot takes no snapshot, so the human reopens each session by hand. `ccl` marks the sessions that the restart ended, and one key reopens them all.

## Features

| Feature | User Stories | Priority | Wave |
|---------|-------------|----------|------|
| Mark ended sessions | As a developer, I see which sessions a restart ended, so that I know what to reopen | must-have | 1 |
| Reopen them | As a developer, I press `R` or run `ccl restore`, so that every marked session reopens | must-have | 1 |

## Scope Boundaries

### In Scope

- An `endedAtRestart` flag on a registry entry
- The TUI status line and `R`, `ccl restore`, and `ccl list`

### Out of Scope

- A new key, a reopen at login, and external sessions

### Deferred

- Nothing deferred

## Acceptance Criteria

- [ ] A fake boot time sits between two sessions' `updatedAt`. After both windows close, only the older session has `endedAtRestart`.
- [ ] With no snapshot job, `R` calls resume once for each flagged session, and a second `R` calls none.
