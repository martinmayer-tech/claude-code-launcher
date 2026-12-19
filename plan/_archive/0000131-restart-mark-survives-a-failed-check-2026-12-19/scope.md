---
title: "Scope - Restart mark survives a failed check"
summary: "The boundaries of the reconcile change."
status: "active"
version: "0.1.0"
---
# Scope - Restart mark survives a failed check

**Feature:** 0000131-restart-mark-survives-a-failed-check
**Version:** 0.36.4

## In Scope

- `Reconcile` in `src/registry/reconcile.go` keeps `updatedAt` on a change to `unknown`
- `Reconcile` sets the mark on a change from `unknown` to `exited`
- `Reconcile` leaves an `exited` entry as it is when a check fails
- Tests for the three acceptance criteria
- The `registry` docs and manifest that describe the rule

## Out of Scope

- The restart mark for a session that no check saw live
- The `ccl list`, TUI, and `ccl restart` displays

## Deferred

Nothing deferred.
