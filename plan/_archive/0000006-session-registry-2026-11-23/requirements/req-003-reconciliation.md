---
title: "Requirement: REQ-003 - Reconciliation"
summary: "Reconcile sets each entry's status from live windows and the process table."
status: "active"
version: "0.2.0"
---
# Requirement: REQ-003 - Reconciliation

**Skill:** [plan](../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000006-session-registry
**Source:** US-003
**Priority:** must-have

## User Story

As an operator, I see each session's true status, so that a closed window shows `window-lost` and an ended process shows `exited`.

## Functional Requirements
- The registry takes a `WindowLister` and a `ProcessLister` as injected interfaces. The production process lister runs `ps -t {tty}`.
- A window matches an entry by `tty` first. If the entry has no `tty`, the window matches by `windowId`, then by title.
- The statuses are `running`, `window-lost`, `exited`, and `unknown`.
- A window and a live process give `running`. A live process and no window give `window-lost`. No live process gives `exited`, with or without a window.
- If a lister returns an error, or the entry has no `tty` to check, the status is `unknown`.
- Reconcile saves the new statuses and the update time under the lock.

## Acceptance Criteria
- [ ] AC-1: Four statuses
  - Given four entries and fake listers that give each entry one of the four outcomes
  - When the registry reconciles
  - Then the entries read `running`, `window-lost`, `exited`, and `unknown`
- [ ] AC-2: Lister failure
  - Given a window lister that returns an error
  - When the registry reconciles
  - Then every entry reads `unknown` and the call returns no error
- [ ] AC-3: Result persists
  - Given a reconcile that changed a status
  - When a new registry loads the folder
  - Then the stored status equals the reconciled one

## Dependencies
- REQ-001
- REQ-002
