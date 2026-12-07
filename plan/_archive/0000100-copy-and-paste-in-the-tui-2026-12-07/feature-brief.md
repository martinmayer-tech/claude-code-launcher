---
title: "Feature Brief - Copy and paste in the TUI"
summary: "The TUI prompts take pasted text, and a mouse drag over any text on screen copies it to the macOS clipboard."
status: "approved"
version: "0.1.0"
---
# Feature Brief - Copy and paste in the TUI

**Feature ID:** 0000100-copy-and-paste-in-the-tui

## Business Goal

The human can't paste a folder path into the add prompt, and can't copy a project path or a session id out of the TUI. Terminal.app ignores OSC 52, so the TUI must write the clipboard itself.

## Features

| Feature | User Stories | Priority | Wave |
|---------|-------------|----------|------|
| Paste into a prompt | As a `ccl` user, I press Cmd+V in a prompt, so that the clipboard text fills the field | must-have | 1 |
| Copy on select | As a `ccl` user, I drag over any text on screen, so that it reaches the clipboard on release | must-have | 1 |

## Target Architecture

### Components

| Component | Type | New or Existing | Responsibility |
|-----------|------|-----------------|---------------|
| tui | component-pack | existing | Handles paste events and mouse selection, and calls the `Backend` clipboard methods |
| cli | component-pack | existing | Implements the clipboard methods with `/usr/bin/pbcopy` and `/usr/bin/pbpaste` |

## Scope Boundaries

### In Scope

- A Bubble Tea v2 paste event inserts its text at the field cursor of an open prompt. Newlines drop out.
- `ctrl+v` in a prompt reads the clipboard through the `Backend`.
- A left-button drag selects text in every view. The selection shows in reverse video and may span lines.
- On release, the TUI copies the selected text through the `Backend` and shows `{n} characters copied`.
- A click with no drag still selects a row.
- Tests and docs for `tui` and `cli`.

### Out of Scope

- A key that copies text. `c` keeps closing a session.
- OSC 52 clipboard writes.
- Any clipboard tool beyond `pbcopy` and `pbpaste`.

### Deferred

- Nothing deferred.

## Acceptance Criteria

- [ ] A paste event sent to each prompt puts its text in the field.
- [ ] A mouse press, motion, and release over text in each view gives the fake backend exactly the text under the selection.
- [ ] A click with no motion moves the row selection and writes nothing to the clipboard.

## Source

Backlog entry 0000098, filed 2026-12-07. The human chose copy on select over a copy key at discovery.
