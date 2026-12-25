---
title: "Scope - Live sessions stay listed"
summary: "The boundaries of the test isolation and the exited row fix."
status: "active"
version: "0.1.0"
---
# Scope - Live sessions stay listed

**Feature:** 0000137-live-sessions-stay-listed
**Version:** 0.36.6

## In Scope

- A temporary `HOME` and a data folder guard in the `cli` test package
- `newJobEnv` replaces `newLister`
- The return of an `exited` row in `Reconcile`
- The external list rule for `exited` rows
- Tests for each, and the living docs of `cli` and `registry`

## Out of Scope

- A manual repair of the real `sessions.json`, because the return repairs `claude-code-launcher-4`
- Changes to `ccl restore` and the TUI
- A new key in `sessions.json`

## Deferred

Nothing deferred.
