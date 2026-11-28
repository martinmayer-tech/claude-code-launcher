---
title: "Scope - Animated kawaii characters in the TUI"
summary: "Defines explicit boundaries of what is in scope and out of scope."
status: "active"
version: "0.1.0"
---
# Scope - Animated kawaii characters in the TUI

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000055-tui-animated-characters
**Version:** 0.17.0

## In Scope

- A cast of kaomoji characters in the `tui` component: happy, sleepy, and dizzy Mochi, Neko, Hamu, and the bye wave.
- A character beside each session row, and Neko, Hamu, and the bye wave for open, snapshot, restore, and close.
- A slow blink timer and a fast animation timer, each running only when needed.
- `--no-motion`, the `motion` setting file, and `ccl motion`.
- Padded frames with a width test that uses `go-runewidth`.

## Out of Scope

- Piyo the chick, because the TUI has no update action.
- A waiting-for-input state, because the registry has no such status.
- A new Go module such as `harmonica`.

## Deferred

- Piyo the chick waits for a TUI key that runs `ccl update`.
- Sleepy Mochi for a waiting session waits for a registry status that reports it. Until then sleepy Mochi shows an exited session.
