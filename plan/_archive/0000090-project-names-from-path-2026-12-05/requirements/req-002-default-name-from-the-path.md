---
title: "Requirement: REQ-002 - Default name from the path"
summary: "ccl project add names a nested folder after its path under the projects folder."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-002 - Default name from the path

**Skill:** [plan](../../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000090-project-names-from-path
**Source:** US-002
**Priority:** must-have

## User Story

As a launcher user, I add a nested folder and get a name from its path, so that I know its repo.

## Functional Requirements
- For a folder under the projects folder, the default name joins each part of the relative path with a hyphen.
- For any other folder, including the projects folder itself, the default name is the folder name.
- `--name` overrides the default. The name rule still applies.

## Acceptance Criteria
- [ ] AC-1: nested and direct
  - Given the projects folder `{home}/d`
  - When the user adds `{home}/d/ravintio/zero` and `{home}/d/solo`
  - Then the names are `ravintio-zero` and `solo`
- [ ] AC-2: outside
  - Given a folder outside the projects folder
  - When the user adds it
  - Then the name is the folder name
- [ ] AC-3: override
  - Given a nested folder
  - When the user adds it with `--name demo`
  - Then the name is `demo`

## Dependencies
- REQ-001
