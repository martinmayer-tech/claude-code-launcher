---
title: "Requirement: REQ-001 - projects-folder-setting"
summary: "`ccl project root` prints the projects folder."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-001 - projects-folder-setting

**Feature:** 0000090-project-names-from-path
**Source:** US-002
**Priority:** must-have

## User Story

As a `ccl` user, I set the projects folder, so that names start below it.

## Functional Requirements

- `ccl project root` prints the projects folder.
- `ccl project root {path}` saves a folder that exists, as an absolute path.
- With no `root` file, the projects folder is `~/d`.
- If the file cannot be read or holds no absolute path, the command fails and names the file.

## Acceptance Criteria

- [ ] AC-1: default
  - Given no `root` file
  - When the user runs `ccl project root`
  - Then it prints `{home}/d` and exits 0
- [ ] AC-2: set
  - Given a folder that exists
  - When the user runs `ccl project root {path}`
  - Then it saves the absolute path, and `ccl project root` prints it
- [ ] AC-3: bad input
  - Given a missing folder, or a `root` file with relative text
  - When the user runs the command
  - Then it exits non-zero and leaves the file as it was

## Dependencies

- `projects` component
