---
title: "Scope - List and close sessions"
summary: "Defines explicit boundaries of what is in scope and out of scope."
status: "active"
version: "0.7.0"
---
# Scope - List and close sessions

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000012-list-close-sessions
**Version:** 0.7.0

## In Scope

- `ccl list [--json]` with the status that the registry reconciles.
- `ccl close {name}` and `ccl close --all`, with `--json`.
- The tty check, the `/exit` step, the `SIGTERM` step, and the wait for no `claude` process.
- An injected clock for the close timeline.
- `List` and `Send` on the terminal adapter and the fake, with two fixed AppleScript files.
- A launcher cleanup when a window closes from a list result.
- The entry marked `exited`, with the session id kept.

## Out of Scope

- A prefix or short name in `ccl close`.
- Snapshot, close all with restore, and the job state. Step 8 owns them.
- The hub flag. Step 10 sets it.
- Resume by short name. Backlog entry 0000027 holds it.

## Deferred

Nothing deferred.
