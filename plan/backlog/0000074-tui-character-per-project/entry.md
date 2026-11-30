---
title: "Backlog Entry: 0000074 - More animation for the TUI characters"
summary: "The TUI characters loop two or three frames each. Give the existing characters more frames, idle actions, and status transitions."
status: "open"
priority: "medium"
theme: "tui"
---
# Backlog Entry: 0000074 - More animation for the TUI characters

**Source feature:** none (human request)

**Source phase:** none (human request)

**Deferral source:** human request

**Date filed:** 2026-11-30

---

## Problem

Each TUI character loops two or three frames (`src/tui/characters.go:57-69`). Every running session shows the same happy Mochi loop. The other characters appear only during rare actions. On 2026-11-30 the human said the characters are fun, and asked for more animation of the existing characters rather than a character per project. The human also asked for bigger and more expressive characters.

## Suggested Action

1. Keep the existing cast: Mochi, Hamu, Piyo, and the wave. Add no new character.
2. Add frames to each loop, such as a blink, a glance, and a small bounce.
3. Play an idle action every so often, such as a yawn or a stretch.
4. Play a short transition when a session changes status, such as falling asleep on `waiting` and waking on `running`.
5. Animate each row on its own frame offset.
6. Draw each character as a bigger, more expressive sprite of 4 to 6 lines in the right pane. Session rows keep the one-line face.

Acceptance: every frame of every character has the width of its first frame. A model test sees the transition frames in order after a status change. `freeze` images show the new frames. Suggested bump: minor.

## Why Deferred

The human asked for the change after the initiative 0000063 delivery. Step 3 of initiative 0000076 takes it.
