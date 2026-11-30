---
title: "Scope - A more colourful TUI"
summary: "Defines explicit boundaries of what is in scope and out of scope."
status: "active"
version: "0.1.0"
---
# Scope - A more colourful TUI

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000080-colourful-tui
**Version:** 0.25.0

## In Scope

- One theme file in `src/tui` with a dark and a light variant of every colour.
- A header with `ccl`, the version, and the counts of projects and running sessions.
- Accent and muted borders, a highlight bar, status badges, and a coloured footer.
- `NO_COLOR` support, and a background colour request after the TUI starts.
- `freeze` images of the dark and light variants.

## Out of Scope

- A new character, or a change to any character frame.
- A user setting for the palette.
- Any change to `tui.Backend`.

## Deferred

- None.
