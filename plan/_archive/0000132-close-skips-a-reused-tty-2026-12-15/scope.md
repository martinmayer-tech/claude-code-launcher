---
title: "Scope - Close skips a reused tty"
summary: "The boundaries of the window lookup change."
status: "active"
version: "0.1.0"
---
# Scope - Close skips a reused tty

**Feature:** 0000132-close-skips-a-reused-tty
**Version:** 0.36.1

## In Scope

- `findWindow` in `src/sessions/close.go` skips the tty match for an exited entry
- Tests for the three acceptance criteria
- The `sessions` docs and manifest that describe the lookup

## Out of Scope

- The tty check in `verify`
- The `ccl list` display and the registry reconcile rules

## Deferred

Nothing deferred.
