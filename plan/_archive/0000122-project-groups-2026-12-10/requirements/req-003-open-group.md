---
title: "Requirement: REQ-003 - open a group"
summary: "ccl open --group opens one session in each project of a group."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-003 - open a group

**Feature:** 0000122-project-groups
**Source:** US-002
**Priority:** must-have

## User Story

As a `ccl` user, I run `ccl open --group {group}` and each project gets a session.

## Functional Requirements

- The command opens one session in each project, in the saved order, with each project's Remote Control setting.
- If one open fails, the rest still open. Each failure prints with its project, and the command exits 1.
- An unknown group, or a group with no project, exits 1 and opens nothing.
- `--name` or a project argument with `--group` is a usage error.
- With `--json`, it prints `{"group","sessions","failures"}`.

## Acceptance Criteria

- [ ] AC-1: one window per project, in order
  - Given a group of two projects
  - When `ccl open --group` runs
  - Then the fake terminal opens one window in each folder, in order
- [ ] AC-2: one failure keeps the rest
  - Given a group whose first project folder cannot open
  - When `ccl open --group` runs
  - Then the second window opens, the failure names the first project, and the exit code is 1
- [ ] AC-3: usage errors
  - Given `--group` with `--name` or with a project
  - When the command runs
  - Then it exits 2 and opens no window
