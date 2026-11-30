---
title: "Scope - Project add saves config only"
summary: "Defines explicit boundaries of what is in scope and out of scope."
status: "active"
version: "0.1.0"
---
# Scope - Project add saves config only

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000077-project-add-config-only
**Version:** 0.22.0

## In Scope

- `runProjectAdd` drops the open call and prints the new success line.
- The `project` summary, the help pages, the contracts, the component docs, and the user guide drop the window.
- A test with a fake session backend sees no `Open` call.
- A `Breaking:` changelog line.

## Out of Scope

- A flag or alias that restores the old behaviour.
- Changes to `ccl open`.
- The TUI.

## Deferred

- None.
