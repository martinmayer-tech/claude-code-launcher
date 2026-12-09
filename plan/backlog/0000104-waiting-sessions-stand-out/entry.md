---
title: "Backlog Entry: 0000104 - Waiting sessions stand out"
summary: "A session that waits for the human shows only a small label in the TUI, and nothing tells the human outside the TUI."
status: "open"
priority: "high"
theme: "tui"
---
# Backlog Entry: 0000104 - Waiting sessions stand out

**Source feature:** none (human request)

**Source phase:** none (human request)

**Deferral source:** human request

**Date filed:** 2026-12-09

---

## Problem

The registry marks a session `waiting` when Claude Code waits for the human. The TUI shows it as a badge colour and a character pose (`src/tui/theme.go`, `src/tui/characters.go`). A project row in the left pane does not show that one of its sessions waits. When the TUI sits behind other windows, the human learns nothing.

## Suggested Action

- A project row with a waiting session shows a marker and a count of waiting sessions.
- The footer shows the total number of waiting sessions when it is above 0.
- While the TUI runs, it sends one macOS notification when a session changes to `waiting`. The notification names the session and its project.
- A `notify` setting turns notifications on or off. `ccl notify on|off` sets it, and a missing setting means on.

The check: a test moves a fake session from `running` to `waiting`, and the fake backend receives one notification. A second refresh in `waiting` sends none.

## Why Deferred

Filed at the human's request for initiative 0000102.
