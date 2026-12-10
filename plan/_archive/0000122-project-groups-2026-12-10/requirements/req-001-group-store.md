---
title: "Requirement: REQ-001 - group store"
summary: "The projects component stores groups and keeps them current on project rename and remove."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-001 - group store

**Feature:** 0000122-project-groups
**Source:** US-001, US-003
**Priority:** must-have

## User Story

As a `ccl` user, I rename or remove a project and its groups follow.

## Functional Requirements

- `projects` keeps one file `groups/{group}` beside `projects/`, with one project name per line in the saved order.
- A group name follows the project name rule. The rule applies before any path join.
- Adding a group refuses a taken name and each unknown project, names each one, and writes nothing.
- A repeated project name saves once.
- A project rename rewrites the name in every group. A project remove drops it from every group.
- A group left empty stays.

## Acceptance Criteria

- [ ] AC-1: groups follow a project
  - Given a group of projects `a` and `c`
  - When the human renames `a` to `b`, then removes `b`
  - Then the group lists `b` after the rename and only `c` after the remove
- [ ] AC-2: a bad add writes nothing
  - Given a taken group name or an unknown project
  - When the human adds the group
  - Then the error names each one and no file changes

## Input Validation

- [ ] Input source: the group name and project names from the command line
- [ ] Allowed pattern: `^[A-Za-z0-9._-]+$`, at most 255 characters, not `.` or `..`
- [ ] Failure behaviour: refuse before any path join
