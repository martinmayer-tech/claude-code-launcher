---
title: "Requirement: REQ-001 - paste into prompts"
summary: "A paste event or ctrl+v fills the open prompt field with the clipboard text, with newlines dropped."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-001 - paste into prompts

**Feature:** 0000100-copy-and-paste-in-the-tui
**Source:** US-001
**Priority:** must-have

## User Story

As a `ccl` user, I press Cmd+V in a prompt, so that the clipboard text fills the field.

## Functional Requirements

- A `tea.PasteMsg` inserts its content at the field cursor of the open prompt.
- The insert drops every newline and carriage return.
- With no prompt open, the model ignores a paste.
- `ctrl+v` in a prompt calls `Backend.Paste` and inserts the text the same way.
- If `Backend.Paste` fails, the status line shows the error and the field stays as it was.
- A paste into the filter prompt updates the filter as a typed key does.

## Acceptance Criteria

- [ ] AC-1: a paste fills each prompt
  - Given the path, name, rename, or filter prompt is open
  - When the model gets a paste event with `/tmp/demo`
  - Then the field holds the text at the cursor
- [ ] AC-2: newlines drop out
  - Given a prompt is open
  - When the model gets a paste event with a newline inside the text
  - Then the field holds the text with no newline
- [ ] AC-3: ctrl+v reads the clipboard
  - Given a prompt is open and the backend holds clipboard text
  - When the human presses `ctrl+v`
  - Then the field holds the clipboard text

## Input Validation

- [ ] Input source: a paste event or the clipboard through the backend
- [ ] Allowed pattern: any text, with newlines removed
- [ ] Failure behaviour: a read error shows on the status line
