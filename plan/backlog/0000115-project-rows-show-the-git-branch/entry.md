---
title: "Backlog Entry: 0000115 - Project rows show the git branch"
summary: "The TUI and ccl project list do not show which branch each project sits on, or whether it has uncommitted changes."
status: "open"
priority: "high"
theme: "tui"
---
# Backlog Entry: 0000115 - Project rows show the git branch

**Source feature:** none (human request)

**Source phase:** none (human request)

**Deferral source:** human request

**Date filed:** 2026-12-10

---

## Problem

A project row in the TUI shows only the project name (`src/tui/view.go`). `ccl project list` shows the name and the folder. To learn which branch a project sits on, the human opens a shell and runs `git status` in the folder.

## Suggested Action

- Each project row in the TUI shows the current branch of its folder. A detached head shows the short commit hash.
- A mark follows the branch when the folder has uncommitted changes to tracked files.
- A folder that is not a git repository shows no branch.
- `ccl project list` adds a branch column, and `--json` adds `branch` and `dirty` fields.

The check: a test backend reports a branch and a dirty state for one project and none for another. The first row shows the branch and the mark, and the second row shows neither.

## Why Deferred

Filed at the human's request for initiative 0000114.
