---
title: "Requirement: req-001 - Close entry 0000124"
summary: "Close the backlog entry with the evidence that no wide name reaches the row."
status: "active"
version: "0.1.0"
---
# Requirement: req-001 - Close entry 0000124

**Skill:** [plan](../skills/ravintio-plan/SKILL.md)
**Feature:** 0000133-wide-project-names-fit-the-row
**Source:** US-001
**Priority:** must-have

## User Story

As a maintainer, I see why no code ships, so that the backlog holds no false defect.

## Functional Requirements
- The discovery record states why no wide name reaches the project row.
- Backlog entry 0000124 no longer exists and the backlog index no longer lists it.
- No file under `src/` changes.

## Acceptance Criteria
- [ ] AC-1: Evidence recorded
  - Given the project name rule `^[A-Za-z0-9._-]+$`
  - When a reader opens `plan/current/discovery.md`
  - Then it shows that `Store.List` rejects a folder with a wide name
- [ ] AC-2: Entry closed
  - Given entry 0000124 was open
  - When the step ships
  - Then `plan/backlog/` holds no 0000124 folder and the index omits it

## Dependencies
- none
