---
title: "Requirement: REQ-003 - Doctor skeleton"
summary: "ccl doctor runs registered checks and reports each result."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-003 - Doctor skeleton

**Skill:** [plan](../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000002-scaffold-and-gates
**Source:** US-003
**Priority:** must-have

## User Story

As an operator, I run `ccl doctor`, so that I see which environment checks pass.

## Functional Requirements
- A check file calls `RegisterCheck` from its `init` function.
- `ccl doctor` runs every check in name order and prints one line per check.
- The first check, `platform`, passes on macOS and fails on any other system.
- `ccl doctor --json` prints one JSON object with a `checks` array. Each item holds `name`, `ok`, and `detail`.
- The exit code is 0 when every check passes and 1 when any check fails.

## Acceptance Criteria
- [ ] AC-1: All checks pass
  - Given every registered check passes
  - When the operator runs `ccl doctor`
  - Then each check prints one line and the exit code is 0
- [ ] AC-2: A check fails
  - Given one registered check fails
  - When the operator runs `ccl doctor --json`
  - Then that item has `ok` set to false and the exit code is 1

## Dependencies
- REQ-002
