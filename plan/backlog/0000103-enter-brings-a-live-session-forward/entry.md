---
title: "Backlog Entry: 0000103 - Enter brings a live session forward"
summary: "Enter on a live session in the TUI opens a new session instead of bringing the session's Terminal window to the front."
status: "open"
priority: "high"
theme: "tui"
---
# Backlog Entry: 0000103 - Enter brings a live session forward

**Source feature:** none (human request)

**Source phase:** none (human request)

**Deferral source:** human request

**Date filed:** 2026-12-09

---

## Problem

In the TUI, `enter` and `o` both run `Backend.Open` for the selected project, in either pane (`src/tui/model.go`, the `keys.Open` case). Enter on a running session in the sessions pane opens one more session. The `terminal` component has `Open`, `Close`, `List`, and `Send`, but no call that brings a window to the front. To reach a live session, the human hunts through Terminal windows.

## Suggested Action

In the sessions pane, `enter` on a `running` or `waiting` session brings its Terminal window to the front and makes Terminal the active app. The `terminal` component gains a `Focus` call that finds the window by id, as `Close` does. The `cli` backend runs it, and the TUI runs no process itself. `o` keeps opening a new session. `enter` on an ended session shows a status line that names `r` to resume.

The check: with a fake terminal, `enter` on a running session calls `Focus` with the entry's window id and opens nothing.

## Why Deferred

Filed at the human's request for initiative 0000102.
