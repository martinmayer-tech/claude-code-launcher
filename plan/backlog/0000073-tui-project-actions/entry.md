---
title: "Backlog Entry: 0000073 - Project actions and a clearer layout in the TUI"
summary: "The TUI can only open a session from a project. Add, remove, rename, and Remote Control need the CLI, and the screen shows no detail for the selected project."
status: "open"
priority: "high"
theme: "tui"
---
# Backlog Entry: 0000073 - Project actions and a clearer layout in the TUI

**Source feature:** none (human request)

**Source phase:** none (human request)

**Deferral source:** human request

**Date filed:** 2026-11-30

---

## Problem

The TUI lists projects and sessions in two boxes (`src/tui/model.go`). On the project list, only `o` (open) and `r` (resume) act on the selected project (`src/tui/keys.go:20-28`). To add, remove, rename, or set Remote Control on a project, the human leaves the TUI and runs `ccl project`. The screen shows no detail for the selected project, such as its folder, its sessions, or its setting. With 15 projects, the list has no filter. On 2026-11-30 the human asked for more UI to select projects and act on them, and to improve what exists.

## Suggested Action

1. **Layout:** a two-pane screen. The left pane lists projects with a session count for each. The right pane shows the selected project: its folder, its Remote Control setting, and its sessions with status.
2. **Project keys:** on the project pane, these keys act on the selected project:
   - `enter` or `o` opens a session.
   - `r` lists past sessions to resume.
   - `a` adds a project from a path prompt, with the name prompt filled from the folder name. It saves config only, as in entry 0000072.
   - `d` removes the project after a `y` confirmation. It closes no session.
   - `e` renames the project from a name prompt.
   - `t` toggles Remote Control.
3. **Filter:** `/` filters the project list by name as the human types. `esc` clears it.
4. **Help:** `?` shows every key in a full help view. The footer shows the keys for the focused pane only.
5. **Mouse:** a click selects a row, and a click on a pane focuses it.
6. **Status line:** each action reports its result in the status line, as close does today.

Acceptance: model tests cover each project key with a fake backend, the filter, and the help view. `freeze` images show the two-pane layout, a prompt, a confirmation, and the filter. The `tui` and `projects` components change, with no schema change. Suggested bump: minor.

## Why Deferred

The human asked for the change after the initiative 0000063 delivery. It waits for the next run.
