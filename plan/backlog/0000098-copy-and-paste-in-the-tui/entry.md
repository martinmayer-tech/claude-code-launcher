---
title: "Backlog Entry: 0000098 - Copy and paste in the TUI"
summary: "The TUI prompts take no pasted text, and the TUI cannot copy a project path or a session id to the clipboard."
status: "open"
priority: "medium"
theme: "tui"
---
# Backlog Entry: 0000098 - Copy and paste in the TUI

**Source feature:** none (human request)

**Source phase:** none (human request)

**Deferral source:** human request

**Date filed:** 2026-12-07

---

## Problem

The human wants to copy and paste text in the TUI to and from the clipboard.

- The path, name, rename, and filter prompts run on the field in `src/tui/field.go`. The model handles no Bubble Tea paste event, so a Cmd+V paste does not fill the field.
- The TUI has no key that copies text. The human can't copy a project path or a session id out of it.
- Terminal.app ignores OSC 52, so a clipboard write through the terminal does not reach the macOS clipboard.

## Suggested Action

Insert pasted text into the active prompt field. Add a `c` key that copies the selected project's path, or the selected session's id, through the `Backend` interface. The `cli` backend writes the clipboard with `pbcopy`. Show the copied text in the status line and list the key in the footer and the help view.

The check: a paste event fills the field, and after `c` the command `pbpaste` returns the copied text.

## Why Deferred

Filed at the human's request for initiative 0000096.
