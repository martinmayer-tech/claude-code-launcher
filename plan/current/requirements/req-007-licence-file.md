---
title: "Requirement: REQ-007 - Third-party licence file"
summary: "The repo lists each linked module and its licence."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-007 - Third-party licence file

**Skill:** [plan](../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000052-session-tui
**Source:** none (acceptance criterion 4)
**Priority:** must-have

## User Story

As a maintainer, I read each linked module and its licence in one file, so that I meet the licence notice terms.

## Functional Requirements
- `THIRD_PARTY_LICENSES.md` at the repo root lists each module that the `ccl` binary links, with its version and licence name.
- A test reads `go list -deps` output through a fake or a fixture and fails when a linked module is missing from the file.

## Acceptance Criteria
- [ ] AC-1: The file names every linked module
  - Given the module list that `go list -deps` reports for the `ccl` command
  - When the test reads `THIRD_PARTY_LICENSES.md`
  - Then each non-standard-library module and its licence name appears in the file

## Dependencies
- REQ-001 (the dependencies arrive with the TUI)
