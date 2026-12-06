---
title: "Requirement: REQ-002 - default-name"
summary: "If the folder sits below the projects folder, the default name joins each part of the relative path with a hyphen."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-002 - default-name

**Feature:** 0000090-project-names-from-path
**Source:** US-001
**Priority:** must-have

## User Story

As a `ccl` user, I add a nested folder, so that its name shows its repo.

## Functional Requirements

- If the folder sits below the projects folder, the default name joins each part of the relative path with a hyphen.
- Otherwise the default name is the folder name.
- `--name` overrides the default.
- Existing projects keep their names.

## Acceptance Criteria

- [ ] AC-1: nested
  - Given a trusted folder `{root}/ravintio/zero`
  - When the user runs `ccl project add` on it
  - Then the project is `ravintio-zero`
- [ ] AC-2: direct and outside
  - Given a trusted folder directly below the projects folder, or outside it
  - When the user adds it
  - Then the project takes the folder name
- [ ] AC-3: override
  - Given a nested folder
  - When the user passes `--name demo`
  - Then the project is `demo`

## Dependencies

- REQ-001
