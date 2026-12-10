---
title: "Requirement: REQ-002 - group command"
summary: "ccl group add, list, and remove, each with a help page."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-002 - group command

**Feature:** 0000122-project-groups
**Source:** US-001
**Priority:** must-have

## User Story

As a `ccl` user, I save a named list of projects, list the groups, and remove one.

## Functional Requirements

- `ccl group add {group} {project}...` saves a group. It needs at least one project.
- `ccl group list [--json]` prints each group with its projects. A group with no project shows `(no projects)`.
- `ccl group remove {group}` deletes the group and keeps its projects.
- A bad name or argument count exits 2. A taken name, an unknown project, or an unknown group exits 1.
- Each command has a help page.

## Acceptance Criteria

- [ ] AC-1: a group round trip
  - Given two projects
  - When the human adds a group, lists it, and removes it
  - Then the list shows both projects in order, and the next list shows no groups
- [ ] AC-2: help pages
  - Given the `group` command
  - When the human asks for help on it or on a subcommand
  - Then the page prints and nothing runs
