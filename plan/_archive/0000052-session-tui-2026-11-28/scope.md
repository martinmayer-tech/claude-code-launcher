---
title: "Scope - TUI to control sessions"
summary: "Defines explicit boundaries of what is in scope and out of scope."
status: "active"
version: "0.1.0"
---
# Scope - TUI to control sessions

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000052-session-tui
**Version:** 0.16.0

## In Scope

- A `tui` component with a Bubble Tea model, its keys, and its views.
- `ccl` with no arguments on a terminal, and `ccl tui`, start the TUI. `ccl --help` still prints help.
- Lists of projects and sessions, with the status and the Remote Control setting.
- Open, resume, close, snapshot, and restore from the TUI.
- A refresh of the session list every 2 seconds.
- `THIRD_PARTY_LICENSES.md` with each linked module and its licence.

## Out of Scope

- Animated characters (step 7 of initiative 0000041).
- Changing the Remote Control setting from the TUI.
- Removing the hub (step 5 of initiative 0000041).

## Deferred

- Hub handling in the TUI. It waits for step 5, which removes the hub.
