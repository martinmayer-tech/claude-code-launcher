---
title: "Requirement: REQ-002 - Command registry"
summary: "Each command registers itself from its own file."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-002 - Command registry

**Skill:** [plan](../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000002-scaffold-and-gates
**Source:** US-002
**Priority:** must-have

## User Story

As a step author, I add a command in its own file, so that two steps never edit one shared list.

## Functional Requirements
- A command file calls `Register` from its `init` function.
- `Register` panics on an empty or duplicate name.
- `ccl --help` lists every registered command by name with its summary, sorted by name.
- An unknown command prints a usage error and exits 2.
- Every command receives the `--json` flag state and prints through one output helper.

## Acceptance Criteria
- [ ] AC-1: Self registration
  - Given a command file that calls `Register` in `init`
  - When `ccl --help` runs
  - Then the output lists that command and no other file changed
- [ ] AC-2: Unknown command
  - Given no command named `nope`
  - When the operator runs `ccl nope`
  - Then stderr holds a usage error and the exit code is 2
- [ ] AC-3: JSON error
  - Given no command named `nope`
  - When the operator runs `ccl nope --json`
  - Then stderr holds one JSON object with an `error` string and the exit code is 2

## Dependencies
- none
