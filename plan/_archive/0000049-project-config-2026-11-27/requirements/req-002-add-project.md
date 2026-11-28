---
title: "Requirement: REQ-002 - Add a project"
summary: "Creates the project folder, writes the path file, and opens the first session."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-002 - Add a project

**Skill:** [plan](../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000049-project-config
**Source:** US-001
**Priority:** must-have

## User Story

As a ccl user, I run `ccl project add {path}`, so that `ccl` knows a folder that Claude Code trusts.

## Functional Requirements
- The command runs the trust check from REQ-001 before it writes anything.
- The project name defaults to the base name of the folder. `--name` sets another name. A name that breaks `^[A-Za-z0-9._-]+$` fails with a usage error.
- If a project of that name exists, the command fails and changes nothing.
- The command creates `~/Library/Application Support/ccl/projects/{name}/` and writes the absolute folder path to its `path` file.
- The command then opens the first session in the folder. If the open fails, the project stays, the command prints the open error, and the exit code is non-zero.

## Acceptance Criteria
- [ ] AC-1: Add writes the project
  - Given a trusted folder and a temporary data folder
  - When `ccl project add {path}` runs
  - Then the project folder holds a `path` file with the folder path
- [ ] AC-2: A taken name fails
  - Given a project named `app`
  - When `ccl project add` runs for another folder named `app`
  - Then it fails and the first project keeps its path
- [ ] AC-3: A failed open keeps the project
  - Given a fake terminal that fails to open
  - When `ccl project add` runs
  - Then the project exists and the exit code is 1

## Dependencies
- REQ-001
- The `sessions` component opens the first session.
