---
title: "Scope - More animation for the TUI characters"
summary: "Defines explicit boundaries of what is in scope and out of scope."
status: "active"
version: "0.1.0"
---
# Scope - More animation for the TUI characters

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000079-tui-character-per-project
**Version:** 0.24.0

## In Scope

- More frames in each loop of Mochi, Hamu, Piyo, and the wave.
- Idle actions, picked at random from a small set.
- Transition frames on a status change.
- A frame offset for each session row.
- Multi-line sprites for every character state, and a sprite in the right pane.
- `freeze` images of the new frames and sprites.

## Out of Scope

- A new character, or a character for each project.
- Colour changes (step 4).
- Any change to `tui.Backend`.

## Deferred

- None.
