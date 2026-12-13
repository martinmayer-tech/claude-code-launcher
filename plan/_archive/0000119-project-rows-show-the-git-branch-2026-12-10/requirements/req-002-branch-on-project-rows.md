---
title: "Requirement: REQ-002 - branch on project rows"
summary: "As the human, I read the branch on each project row, so that I open no shell."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-002 - branch on project rows

**Feature:** 0000119-project-rows-show-the-git-branch
**Source:** US-001
**Priority:** must-have

## User Story

As the human, I read the branch on each project row, so that I open no shell.

## Functional Requirements

- `Backend.GitStates(paths)` returns the state of each folder that has a branch.
- The model reads it in a command after each full load, and then every 10 seconds.
- The row shows the branch after the name in the dim colour, with `*` after it when dirty, as in `main *`.
- A long branch shortens with `…`. The name keeps priority, and the row stays on one line.

## Acceptance Criteria

- [ ] AC-1: the rows show the state
  - Given a fake backend with a dirty `main` for the first project and nothing for the second
  - When the TUI loads
  - Then the first row shows `main *` and the second row shows no branch
- [ ] AC-2: the read repeats off the UI loop
  - Given a loaded model
  - When the git timer fires after the branch changes
  - Then the row shows the new branch
- [ ] AC-3: a long branch shortens
  - Given a branch longer than the pane
  - When the TUI draws the row
  - Then the branch ends with `…` and the row fits the pane

## Input Validation

- [ ] Input source: the backend map
- [ ] Allowed pattern: any branch name
- [ ] Failure behaviour: a missing entry draws no branch
