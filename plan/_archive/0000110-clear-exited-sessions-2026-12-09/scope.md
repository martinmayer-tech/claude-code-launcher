---
title: "Scope - Clear exited sessions"
summary: "The boundaries of step 3 of initiative 0000102."
status: "active"
version: "0.1.0"
---
# Scope - Clear exited sessions

**Feature:** 0000110-clear-exited-sessions

## In Scope

- The prune of exited entries in `sessions`, through `Registry.Remove`
- `ccl list --prune` and the 7-day drop in `ccl list`
- `Backend.DropOld` and `Backend.Forget`, and their `cli` implementation
- The `x` key with its second-press confirmation, and the first-load drop
- Tests and the docs of `sessions`, `tui`, and `cli`

## Out of Scope

- Removing a launcher file
- A setting for the 7-day limit
- Sessions that `ccl` did not open

## Deferred

Nothing deferred.
