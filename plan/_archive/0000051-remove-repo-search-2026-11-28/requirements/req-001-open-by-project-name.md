---
title: "Requirement: REQ-001 - Open and resume by project name"
summary: "ccl open and ccl resume accept a project name and nothing else."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-001 - Open and resume by project name

**Skill:** [plan](../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000051-remove-repo-search
**Source:** US-001, US-002
**Priority:** must-have

## User Story

As a ccl user, I run `ccl open {name}` or `ccl resume {name}` with a project name, so that `ccl` opens only projects I added.

## Functional Requirements
- `ccl open {name}` and `ccl resume {name}` look the name up in the project list. The project's folder is the folder to open.
- A name that no project has fails with an error that names `ccl project add`.
- A path, a short name, or any text that fails the project name rule is a usage error. The error names `ccl project list`.
- The command never scans a folder, reads an alias, or reads `CCL_ROOTS`.

## Acceptance Criteria
- [ ] AC-1: A project name opens its folder
  - Given a project named `app` and the fake adapter
  - When `ccl open app` runs
  - Then the adapter opens the folder of `app`
- [ ] AC-2: An unadded repo fails
  - Given a fake home with a git repo under `~/d` and no project config
  - When `ccl open {repo}` runs
  - Then the command exits non-zero, opens nothing, and names `ccl project add`
- [ ] AC-3: A path argument fails
  - Given a project named `app`
  - When `ccl open ./app` or `ccl resume /work/app` runs
  - Then the command exits with a usage error and opens nothing

## Dependencies
- none
