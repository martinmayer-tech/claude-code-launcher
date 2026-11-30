---
title: "Backlog Entry: 0000074 - A character for each project in the TUI"
summary: "Every running session shows the same Mochi face, so the human has seen one character. Give each project its own character, with a face for each status."
status: "open"
priority: "medium"
theme: "tui"
---
# Backlog Entry: 0000074 - A character for each project in the TUI

**Source feature:** none (human request)

**Source phase:** none (human request)

**Deferral source:** human request

**Date filed:** 2026-11-30

---

## Problem

`sessionCharacter` picks a character from the session status alone (`src/tui/characters.go:97`). Every running session shows Mochi `(｡•ᴗ•｡)`. The other characters appear only during rare actions: Hamu for snapshot and restore, Piyo for update, and the wave on close. On 2026-11-30 the human said the characters are fun, but the human has seen only one so far.

## Suggested Action

1. Add a cast of at least six characters, each with a face for `running`, `waiting`, and `exited`, and a colour of its own.
2. Pick a project's character from a stable hash of the project name, so it stays the same across runs.
3. Show the character beside the project in the project list, and beside each of its sessions.
4. Animate each character on its own frame offset, so the rows don't move in step.
5. Keep the action characters (Hamu, Piyo, and the wave) for their actions.

Acceptance: a test checks that every frame of every character has the column width of its first frame, as `go-runewidth` measures it. A test checks that one project name always maps to the same character. `freeze` images show at least six projects with different characters. Each glyph must render in Terminal, so prefer glyphs that the `freeze` default font also draws. Suggested bump: minor.

## Why Deferred

The human asked for the change after the initiative 0000063 delivery. It waits for the next run.
