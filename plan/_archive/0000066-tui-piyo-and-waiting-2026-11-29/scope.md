---
title: "Scope - Piyo and a waiting state in the TUI"
summary: "Defines explicit boundaries of what is in scope and out of scope."
status: "active"
version: "0.1.0"
---
# Scope - Piyo and a waiting state in the TUI

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000066-tui-piyo-and-waiting
**Version:** 0.21.0

## In Scope

- Key `u`, its confirmation, `Backend.Update`, `Backend.UpdateStatus`, and Piyo.
- The registry status `waiting` and its reader of the Claude Code session files.
- Sleepy Mochi for `waiting` and a new face for `exited`.
- A snapshot that keeps a `waiting` session.
- The component docs, the user guide, and TUI images from `freeze`.

## Out of Scope

- Claude Code settings and hooks.
- Showing what a session waits for.
- Any other new key.

## Deferred

- None.
