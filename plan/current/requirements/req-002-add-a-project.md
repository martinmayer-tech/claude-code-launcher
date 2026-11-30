---
title: "Requirement: REQ-002 - Add a project"
summary: "The `a` key adds a project from a path prompt and a name prompt."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-002 - Add a project

**Skill:** [plan](../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000078-tui-project-actions
**Source:** US-002
**Priority:** must-have

## User Story

As a launcher user, I add a project with one key, so that I never leave the TUI.

## Functional Requirements
- `a` opens a path prompt built on the `field` type. `enter` moves to a name prompt that holds the folder's base name.
- `enter` on the name prompt calls `Backend.AddProject(path, name)`. The status line shows the result and the list reloads.
- `esc` cancels either prompt and writes nothing. A backend error shows as `error:` in the status line.
- `tilde` expansion and the trust check stay in the backend, as in `ccl project add`.

## Acceptance Criteria
- [ ] AC-1: Add flow
  - Given a fake backend and the project pane
  - When a test presses `a`, types `/p/demo`, presses `enter` twice
  - Then the backend received `AddProject("/p/demo", "demo")` and the status line shows its result
- [ ] AC-2: Edit the name
  - Given the name prompt filled with `demo`
  - When a test clears it, types `x`, and presses `enter`
  - Then the backend received the name `x`
- [ ] AC-3: Cancel and error
  - Given an open prompt and a backend that fails
  - When a test presses `esc`, then repeats the flow with the failure
  - Then `esc` makes no call and the failure shows as `error:` in the status line

## Dependencies
- none
