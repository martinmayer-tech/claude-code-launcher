---
title: "Requirement: REQ-002 - Hub shows the update status"
summary: "Hub shows the update status."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-002 - Hub shows the update status

**Skill:** [plan](../skills/ravintio-plan/SKILL.md)
**Feature:** 0000037-hub-reads-update-status
**Source:** US-002
**Priority:** must-have

## User Story

As a ccl user, I run `ccl hub start`, so that I see the result of the last update.

## Functional Requirements
- `ccl hub start` prints the text of `update.json` after `Update status:`.
- With no file, `ccl hub start` prints no status line.

## Acceptance Criteria
- [ ] AC-1: A written status shows
  - Given a status that `lifecycle` wrote through its own code
  - When the test runs `ccl hub start` with fakes
  - Then the output holds `Update status:` and a field of that status
- [ ] AC-2: A missing file shows nothing
  - Given no status file
  - When the test runs `ccl hub start` with fakes
  - Then the output holds no `Update status:` line

## Dependencies
- REQ-001.
