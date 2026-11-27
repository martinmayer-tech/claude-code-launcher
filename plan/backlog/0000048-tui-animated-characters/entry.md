---
title: "Backlog Entry: 0000048 - Animated kawaii characters in the TUI"
summary: "Adds a cast of animated kawaii characters that show each session's state in the TUI."
status: "open"
priority: "medium"
theme: "tui"
---
# Backlog Entry: 0000048 - Animated kawaii characters in the TUI

**Source feature:** none (human request)

**Source phase:** none (human request)

**Deferral source:** human request

**Date filed:** 2026-11-27

---

## Problem

The TUI from entry 0000044 shows each session's state as text. The human wants the TUI to feel playful, with animated kawaii characters that show each state at a glance.

## Suggested Action

Add a cast of original characters, drawn in kaomoji, that animate on a Bubble Tea tick:

| Character | Shows | Frames |
|-----------|-------|--------|
| Mochi, a round blob | A running session | `(｡•ᴗ•｡)` blinks to `(｡-ᴗ-｡)` every few seconds |
| Mochi, sleepy | A session waiting for input | `(－ω－) z`, then `zZ`, then `zZz` |
| Mochi, dizzy | A failed or lost session | `(×﹏×)` with twinkling `✦` and `✧` sparks |
| Neko, a courier cat | A session opening | `ฅ^•ﻌ•^ฅ` trots across the row |
| Hamu, a hamster | Snapshot and restore | Puffs its cheeks `(っ˘ω˘ς )` to store sessions, then lets them out on restore |
| Piyo, a chick | An update | `( •ө• )` hatches from `( ◯ )` when the upgrade finishes |
| Bye wave | A closed session | `(｡•ᴗ•｡)ﾉ゛` waves once, then the row fades |

- Use Lip Gloss for pastel colours. Use `harmonica` for spring motion if a frame list can't give the motion.
- Run the timer only while a character animates.
- Add a `--no-motion` flag and a `motion` setting that show static faces.

Observable conditions:

- A test sends tick messages to the TUI model and gets the expected frame sequence for each state.
- With `--no-motion`, the model schedules no tick.
- Every frame of a character renders at the same column width, as `go-runewidth` measures it.

## Why Deferred

The human asked for the cast as its own step after the TUI, so the TUI's controls ship first.
