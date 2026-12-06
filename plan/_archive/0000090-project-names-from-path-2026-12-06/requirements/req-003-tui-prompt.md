---
title: "Requirement: REQ-003 - tui-prompt"
summary: "The name prompt holds the default name of `ccl project add`."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-003 - tui-prompt

**Feature:** 0000090-project-names-from-path
**Source:** US-003
**Priority:** must-have

## User Story

As a TUI user, I add a project, so that the name prompt offers the same name as the command.

## Functional Requirements

- The name prompt holds the default name of `ccl project add`.
- If the backend fails, the prompt opens empty and the status line shows the error.

## Acceptance Criteria

- [ ] AC-1: same name
  - Given a nested folder below the projects folder
  - When the user enters its path in the add prompt
  - Then the name prompt holds the joined name
- [ ] AC-2: error
  - Given a `root` file that holds no absolute path
  - When the user enters a path
  - Then the name prompt is empty and the status line shows the error

## Dependencies

- REQ-002
