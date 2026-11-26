---
title: "Requirement: REQ-001 - Shared status path"
summary: "Shared status path."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-001 - Shared status path

**Skill:** [plan](../skills/ravintio-plan/SKILL.md)
**Feature:** 0000037-hub-reads-update-status
**Source:** US-001
**Priority:** must-have

## User Story

As a ccl developer, I take the status file path from `lifecycle`, so that the hub and the job cannot drift apart.

## Functional Requirements
- `lifecycle` exports `StatusPath(dir string) string`, which returns the path of `update.json` in `dir`.
- `writeStatus` and `ReadStatus` use the same name through one constant.
- `src/cli/hub.go` takes the hub's `StatusFile` from `lifecycle.StatusPath`.

## Acceptance Criteria
- [ ] AC-1: Path matches the written file
  - Given an updater that wrote a status into a folder
  - When a test calls `StatusPath` on that folder
  - Then the file at that path exists and holds the status
- [ ] AC-2: The hub wiring uses the export
  - Given the default hub starter
  - When a test compares its `StatusFile` with `lifecycle.StatusPath` for the registry folder
  - Then the two paths are equal

## Dependencies
- None.
