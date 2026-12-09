---
title: "Scope - Show sessions ccl did not open"
summary: "The boundaries of step 4 of initiative 0000102."
status: "active"
version: "0.1.0"
---
# Scope - Show sessions ccl did not open

**Feature:** 0000111-show-sessions-ccl-did-not-open

## In Scope

- The reader of `~/.claude/sessions/*.json` in `registry`
- External rows in `ccl list` and the TUI, for a `cwd` that equals a project folder
- `enter` on an external row, and the refusals of `c`, `x`, `r`, and `ccl close`
- Tests and the docs of `registry`, `cli`, and `tui`

## Out of Scope

- Writing an external session to the registry
- Closing, resuming, or removing an external session
- A `cwd` below a project folder, and a folder that no project holds

## Deferred

Nothing deferred.
