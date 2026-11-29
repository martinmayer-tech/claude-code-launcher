---
title: "Backlog Entry: 0000061 - Piyo and a waiting state in the TUI"
summary: "Adds the Piyo the chick character and a waiting-for-input state that step 7 deferred."
status: "open"
priority: "low"
theme: "tui"
---
# Backlog Entry: 0000061 - Piyo and a waiting state in the TUI

**Source feature:** 0000055-tui-animated-characters

**Source phase:** P0

**Deferral source:** retrospective plan/retrospectives/0000055-tui-animated-characters-2026-11-28.md

**Date filed:** 2026-11-28

---

## Problem

Step 7 shipped five characters. Piyo the chick needs a TUI key that runs `ccl update`. Sleepy Mochi for a session that waits for input needs a registry status that reports it. Neither exists, so sleepy Mochi shows an exited session.

## Suggested Action

- Add a `Backend.Update` call and a TUI key. Play Piyo `( ◯ )` then `( •ө• )` while the update runs and when it finishes.
- Add a waiting status to the registry if Claude Code reports one. Then move sleepy Mochi to that status and show a different face for an exited session.

Observable conditions:

- A model test sends the update key and sees the fake backend receive `Update`, and Piyo frames in sequence.
- Every frame of Piyo has one column width, as `go-runewidth` measures it.

## Why Deferred

The chart scoped step 7 to the TUI that existed after step 4. No update key and no waiting status existed.
