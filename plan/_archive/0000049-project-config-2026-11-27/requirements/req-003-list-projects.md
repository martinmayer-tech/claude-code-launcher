---
title: "Requirement: REQ-003 - List projects"
summary: "Lists each project and its folder in a new process."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-003 - List projects

**Skill:** [plan](../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000049-project-config
**Source:** US-003
**Priority:** must-have

## User Story

As a ccl user, I run `ccl project list`, so that I see each project and its folder.

## Functional Requirements
- The command reads `projects/` at each call and holds no cache.
- Text output prints one `name  path` line per project, sorted by name. `--json` prints `{"projects":[{"name","path"}]}`.
- A missing `projects/` folder gives an empty list and exit 0.
- A project folder with no valid `path` file fails the list and names the folder.

## Acceptance Criteria
- [ ] AC-1: A new process sees the project
  - Given a project that an earlier call added
  - When `ccl project list` runs
  - Then the output holds the name and the path
- [ ] AC-2: First run lists nothing
  - Given no `projects/` folder
  - When `ccl project list` runs
  - Then it exits 0 with an empty list

## Dependencies
- REQ-002
