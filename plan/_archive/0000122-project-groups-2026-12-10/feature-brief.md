---
title: "Feature Brief - Project groups"
summary: "The human saves a named list of projects and opens a session in each one with one command."
status: "approved"
version: "0.1.0"
---
# Feature Brief - Project groups

**Feature ID:** 0000122-project-groups

## Business Goal

`ccl open {project}` opens one session in one project. The human often starts work in the same set of projects and runs one command for each. After this change, one command opens the whole set.

## Features

| Feature | User Stories | Priority | Wave |
|---------|-------------|----------|------|
| Save, list, and remove groups | As a `ccl` user, I save a named list of projects, so that I can open them together | must-have | 1 |
| Open a group | As a `ccl` user, I run `ccl open --group {group}`, so that each project gets a session | must-have | 1 |
| Keep groups current | As a `ccl` user, I rename or remove a project and its groups follow | must-have | 1 |

## Scope Boundaries

### In Scope

- `ccl group add`, `ccl group list`, `ccl group remove`, and a help page for each.
- `ccl open --group {group}`.
- Group updates on project rename and remove.

### Out of Scope

- Any TUI change.
- Editing an existing group in place.

### Deferred

- Nothing deferred.

## Acceptance Criteria

- [ ] A test saves a group of two projects and runs `ccl open --group`. The fake terminal opens one window in each folder, in order.
- [ ] After `ccl project rename a b`, the group lists `b`. After `ccl project remove b`, the group lists neither.

## Source

Backlog entry 0000118, filed 2026-12-10. Initiative 0000114, step 4.
