---
title: "Requirement: REQ-001 - Add saves config only"
summary: "ccl project add checks trust, saves the project, and opens no window."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-001 - Add saves config only

**Skill:** [plan](../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000077-project-add-config-only
**Source:** US-001
**Priority:** must-have

## User Story

As a launcher user, I run `ccl project add {path}`, so that the project lands on disk and no window opens.

## Functional Requirements
- `runProjectAdd` checks trust and calls `Store.Add`. It never calls `newOpener` or `Opener.Open`.
- `openFailed` has no caller, so the step deletes it.
- The JSON output holds `name` and `path`. It holds no `sessionId` and no `windowId`.
- The `project` summary, the `project add` page, the `project` page, and the `ccl --help` line say that add opens no window.
- `src/projects/docs/interface-contract.md` and the other living docs match the new behaviour.

## Acceptance Criteria
- [ ] AC-1: No open call
  - Given a fake session backend and a trusted folder
  - When a test runs `project add`
  - Then the project is on disk and the backend received no `Open` call
- [ ] AC-2: Help pages
  - Given each help page
  - When a test reads the `project add` page, the `project` page, and the `ccl --help` line
  - Then none says that add opens a window, and the add page says that it opens none
- [ ] AC-3: Contract
  - Given `src/projects/docs/interface-contract.md`
  - When a reader looks up `ccl project add`
  - Then the row says that the command opens no session

## Dependencies
- none
