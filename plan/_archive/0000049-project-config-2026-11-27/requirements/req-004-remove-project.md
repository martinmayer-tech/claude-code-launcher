---
title: "Requirement: REQ-004 - Remove a project"
summary: "Removes the project folder and leaves the repo alone."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-004 - Remove a project

**Skill:** [plan](../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000049-project-config
**Source:** US-004
**Priority:** must-have

## User Story

As a ccl user, I run `ccl project remove {name}`, so that `ccl` forgets a project and keeps the folder.

## Functional Requirements
- The command deletes `projects/{name}/` and nothing else.
- A name that breaks the name rule fails with a usage error before any path join.
- An unknown name fails and names `ccl project list`.

## Acceptance Criteria
- [ ] AC-1: Remove deletes the project folder only
  - Given a project and its repo folder
  - When `ccl project remove {name}` runs
  - Then the project folder is gone and the repo folder is intact
- [ ] AC-2: A name with a separator fails
  - Given the name `../x`
  - When `ccl project remove ../x` runs
  - Then it exits 2 and deletes nothing

## Dependencies
- REQ-002
