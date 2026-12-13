---
title: "Backlog Entry: 0000118 - Project groups"
summary: "The human opens the same set of projects often, and ccl opens only one project per command."
status: "open"
priority: "medium"
theme: "projects"
---
# Backlog Entry: 0000118 - Project groups

**Source feature:** none (human request)

**Source phase:** none (human request)

**Deferral source:** human request

**Date filed:** 2026-12-10

---

## Problem

`ccl open {project}` opens one session in one project. The human often starts work in the same set of projects, and runs one command per project.

## Suggested Action

- `ccl group add {group} {project}...` saves a named list of projects.
- `ccl group list` and `ccl group remove {group}` show and delete groups.
- `ccl open --group {group}` opens one session in each project of the group, in order.
- A project rename updates every group that names it, and a project remove drops it from every group.

The check: a test saves a group of two projects and runs `ccl open --group`. The fake terminal opens one window in each project folder, in order.

## Why Deferred

Filed at the human's request for initiative 0000114.
