---
title: "Requirement: REQ-003 - Correct docs"
summary: "Correct docs."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-003 - Correct docs

**Skill:** [plan](../skills/ravintio-plan/SKILL.md)
**Feature:** 0000037-hub-reads-update-status
**Source:** US-003
**Priority:** should-have

## User Story

As a ccl developer, I read the hub docs, so that they name the file that `lifecycle` writes.

## Functional Requirements
- `src/hub/docs/dependencies.md`, `src/hub/docs/quirks.md`, and `src/hub/component.yml` name `update.json`.
- The quirks doc records that the hub prints the raw JSON text.

## Acceptance Criteria
- [ ] AC-1: No stale name
  - Given the repo after the step
  - When a search runs for `update-status.json` in `src/` and `docs/`
  - Then it finds nothing

## Dependencies
- REQ-001.
