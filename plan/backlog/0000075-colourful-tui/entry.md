---
title: "Backlog Entry: 0000075 - A more colourful TUI"
summary: "The TUI uses grey borders, plain rows, and colour only on headings and characters. Give it one palette, coloured status badges, a highlight bar, and a header."
status: "open"
priority: "medium"
theme: "tui"
---
# Backlog Entry: 0000075 - A more colourful TUI

**Source feature:** none (human request)

**Source phase:** none (human request)

**Deferral source:** human request

**Date filed:** 2026-11-30

---

## Problem

The TUI draws grey borders and plain text rows. Colour appears only on the pane headings, the characters, and the status line (`plan/_archive/0000066-tui-piyo-and-waiting-2026-11-29/screenshots/`). The selected row shows only a `>` marker, and each status is plain text. On 2026-11-30 the human asked for a TUI that is more colourful and beautiful.

## Suggested Action

1. **Palette:** one theme file in `src/tui` holds every colour, with a light and a dark variant.
2. **Header:** a title bar with `ccl`, the version, and counts of projects and running sessions.
3. **Panes:** rounded borders. The focused pane takes the accent colour, and the other pane stays muted.
4. **Selection:** a full-width highlight bar on the selected row.
5. **Status badges:** `running` in green, `waiting` in amber, and `exited` in grey, each as a small badge.
6. **Footer:** key names in the accent colour and their labels muted.
7. **Plain output:** if the environment holds `NO_COLOR`, the TUI draws no colour and keeps the same layout.

The TUI may ask for the background colour only after it starts, through Bubble Tea v2. No package `init` may query the terminal, so `ccl --help` stays under 0.5 seconds.

Acceptance: a model test checks that `NO_COLOR` gives output with no colour codes. The `ccl --help` timing stays under 0.5 seconds. `freeze` images show the dark and light variants. Suggested bump: minor.

## Why Deferred

The human asked for the change after the initiative 0000063 delivery. It waits for the next run.
