---
title: "Requirement: REQ-001 - Launcher cleanup"
summary: "ccl list and ccl close remove the launcher of each ended session and keep running ones."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-001 - Launcher cleanup

**Skill:** [plan](../skills/ravintio-plan/SKILL.md)
**Feature:** 0000054-launcher-cleanup
**Source:** US-001
**Priority:** must-have

## User Story

As a ccl user, I run `ccl list` or `ccl close`, so that the launchers of ended sessions disappear and live ones stay.

## Functional Requirements
- `terminal.PruneLaunchers(dir, keep, olderThan)` removes each file named `launcher-{uuid}.sh` in `dir` whose uuid is not in `keep` and whose modification time is before `olderThan`.
- The prune touches no other file and follows no symlink.
- A missing folder returns no error.
- `sessions.PruneLaunchers` lists the live windows and builds `keep` from every window except one that belongs to an `exited` entry. It uses a cut-off of one minute before `now`.
- If the window list fails, the prune removes nothing.
- `ccl list` runs the prune after `Reconcile`. `ccl close` runs it after each close. A prune failure never fails either command.

## Acceptance Criteria
- [ ] AC-1: Ended session loses its launcher
  - Given a fake terminal with two windows, one whose entry is `exited` and one whose entry is `running`, and both launchers older than one minute
  - When `ccl list` runs
  - Then the launcher of the exited session is gone and the launcher of the running session stays
- [ ] AC-2: A young launcher stays
  - Given a launcher younger than one minute that no window claims
  - When the prune runs
  - Then the launcher stays
- [ ] AC-3: A failed window list removes nothing
  - Given a fake terminal whose `List` fails
  - When the prune runs
  - Then every launcher stays and `ccl list` still prints

## Dependencies
- The `terminal` launcher naming and the window title `ccl:{name}:{uuid}` (ADR 0000019).
- The `registry` statuses from `Reconcile`.
