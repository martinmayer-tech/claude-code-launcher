---
title: "Requirement: REQ-002 - Remove the repos component"
summary: "ccl repos, the repos component, and its config go. ccl project list replaces the command."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-002 - Remove the repos component

**Skill:** [plan](../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000051-remove-repo-search
**Source:** US-003
**Priority:** must-have

## User Story

As a ccl user, I use `ccl project list` in place of `ccl repos`, so that one command lists my folders.

## Functional Requirements
- `ccl repos` is not a command. `ccl repos` prints the unknown command error.
- The `src/repos/` folder, its manifest, and its data contract are gone. `product.yml` and the docs no longer list `repos`.
- No code reads `CCL_ROOTS`, the `roots` and `aliases` fields, or the `~/d` default.
- This is a destructive data change. The human approves it before the agent deletes the component.

## Acceptance Criteria
- [ ] AC-1: The command is gone
  - Given the built binary
  - When `ccl repos` runs
  - Then the command exits non-zero with the unknown command error
- [ ] AC-2: The component is gone
  - Given the repo tree
  - When a test lists `src/` and reads `product.yml`
  - Then neither names `repos`
- [ ] AC-3: The project list replaces the command
  - Given two projects
  - When `ccl project list` runs
  - Then the output lists both names and folders

## Dependencies
- REQ-001
