---
title: "Requirement: REQ-001 - Version output"
summary: "ccl prints its version as text or JSON."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-001 - Version output

**Skill:** [plan](../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000002-scaffold-and-gates
**Source:** US-001
**Priority:** must-have

## User Story

As an operator, I run `ccl --version --json`, so that a script reads the version as JSON.

## Functional Requirements
- `ccl --version` prints `ccl {version}` and exits 0.
- `ccl --version --json` prints `{"version":"{version}"}` and exits 0.
- The build sets the version with a linker flag. Without the flag the version reads `dev`.

## Acceptance Criteria
- [ ] AC-1: JSON version
  - Given a built `ccl`
  - When the operator runs `ccl --version --json`
  - Then stdout holds one JSON object with a `version` string and the exit code is 0
- [ ] AC-2: Text version
  - Given a built `ccl`
  - When the operator runs `ccl --version`
  - Then stdout holds `ccl {version}` and the exit code is 0

## Dependencies
- none
