---
title: "Requirement: REQ-002 - Side effects on each page"
summary: "Each help page states what the command changes, and project add and open name the new Terminal window."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-002 - Side effects on each page

**Skill:** [plan](../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000064-standard-cli-help
**Source:** US-002
**Priority:** must-have

## User Story

As a launcher user, I read what a command changes on its help page, so that no window opens or closes by surprise.

## Functional Requirements
- Each page holds a `Changes` text that states what the command changes.
- The `project add` and `open` pages name the new Terminal window.
- The `close`, `update`, `restart`, `snapshot`, `restore`, and `uninstall` pages name the windows they close or change.
- The `project` summary in the command list names the window that `project add` opens.

## Acceptance Criteria
- [ ] AC-1: The project add page names the window
  - Given the `project add` page
  - When a test reads its text
  - Then the text names a new Terminal window
- [ ] AC-2: The window commands name their windows
  - Given the pages of `open`, `close`, `update`, `restart`, `snapshot`, `restore`, and `uninstall`
  - When a test reads each text
  - Then each text contains the word `window`

## Dependencies
- REQ-001
