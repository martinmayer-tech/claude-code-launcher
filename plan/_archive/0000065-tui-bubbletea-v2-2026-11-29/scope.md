---
title: "Scope - TUI on Bubble Tea v2 with no start-up delay"
summary: "Defines explicit boundaries of what is in scope and out of scope."
status: "active"
version: "0.1.0"
---
# Scope - TUI on Bubble Tea v2 with no start-up delay

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000065-tui-bubbletea-v2
**Version:** 0.20.0

## In Scope

- Replace the three v1 Charm modules with their v2 versions in `go.mod`.
- Port the `tui` model, keys, views, run function, and tests to the v2 API.
- Time `ccl --help` and `ccl project list` in a silent pseudo terminal.
- Capture each TUI state before and after the port, and render the images with `freeze`.
- Build `ccl-tui` only if v2 still queries the terminal at start-up.
- Update the component docs, the user guide, and the third-party licence file.

## Out of Scope

- Piyo, the update key, and the waiting state.
- A change to the layout, the keys, or the characters.
- A new data store or a registry change.

## Deferred

- None.
