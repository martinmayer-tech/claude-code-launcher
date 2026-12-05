---
title: "Requirement: REQ-001 - Projects folder setting"
summary: "ccl project root shows or sets the folder that default names start from."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-001 - Projects folder setting

**Skill:** [plan](../../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000090-project-names-from-path
**Source:** US-001
**Priority:** must-have

## User Story

As a launcher user, I show or set the projects folder, so that names start from my own root.

## Functional Requirements
- `ccl project root` prints the projects folder. The default is `{home}/d`.
- `ccl project root {path}` saves an existing folder as an absolute path in the `root` file. The `projects` component owns the file.
- A missing, unreadable, empty, or relative value means the default.

## Acceptance Criteria
- [ ] AC-1: default
  - Given no `root` file
  - When the user runs `ccl project root`
  - Then it prints `{home}/d` and exits 0
- [ ] AC-2: set
  - Given an existing folder
  - When the user runs `ccl project root {path}`
  - Then a later `ccl project root` prints its absolute path
- [ ] AC-3: bad input
  - Given a path that is not an existing folder, or two arguments
  - When the user runs `ccl project root`
  - Then it exits 1 for the path and 2 for the arguments, and saves nothing

## Dependencies
- ADR-0000036
