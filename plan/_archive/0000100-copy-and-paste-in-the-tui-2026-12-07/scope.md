---
title: "Scope - Copy and paste in the TUI"
summary: "The boundaries of step 2."
status: "active"
version: "0.1.0"
---
# Scope - Copy and paste in the TUI

**Feature:** 0000100-copy-and-paste-in-the-tui

## In Scope

- Paste events and `ctrl+v` in the four prompts
- Copy on select in every view
- `Backend.Copy` and `Backend.Paste`, and their `cli` implementation
- Tests and the docs of `tui` and `cli`

## Out of Scope

- A key that copies text
- OSC 52 clipboard writes
- Any clipboard tool beyond `pbcopy` and `pbpaste`
- A rectangular selection

## Deferred

Nothing deferred.
