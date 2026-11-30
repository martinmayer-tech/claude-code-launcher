---
title: "Scope - Project actions and two panes in the TUI"
summary: "Defines explicit boundaries of what is in scope and out of scope."
status: "active"
version: "0.1.0"
---
# Scope - Project actions and two panes in the TUI

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000078-tui-project-actions
**Version:** 0.23.0

## In Scope

- The two-pane layout, which stacks below 80 columns.
- The keys `enter`, `o`, `r`, `a`, `d`, `e`, `t`, `/`, and `?` on the project pane.
- Path and name prompts built on a small `field` type.
- `Store.Rename` and `ccl project rename`.
- Mouse click and wheel support.
- A status-line result for each action.
- `freeze` images of the new states.

## Out of Scope

- A character for each project (step 3).
- Colour changes (step 4).
- A confirmation before rename or a Remote Control toggle.
- Closing sessions when the human removes a project.

## Deferred

- None.
