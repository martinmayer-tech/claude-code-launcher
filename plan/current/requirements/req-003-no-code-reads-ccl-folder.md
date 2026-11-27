---
title: "Requirement: REQ-003 - No code reads ~/.ccl/"
summary: "A guard test proves that no code reads the old config folder."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-003 - No code reads ~/.ccl/

**Skill:** [plan](../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000051-remove-repo-search
**Source:** US-003
**Priority:** must-have

## User Story

As a maintainer, I remove the `repos` component and `~/.ccl/repos.json`, so that no code reads `~/.ccl/`.

## Functional Requirements
- A test scans the Go source files that ship in the binary. It fails on any reference to `.ccl` outside one file.
- The one file is the doctor check of REQ-004. It checks that the old file exists and never opens it.

## Acceptance Criteria
- [ ] AC-1: The guard test passes
  - Given the Go source under `src/`
  - When the guard test scans every non-test file
  - Then only the doctor check file names `.ccl`, and that file holds no `ReadFile` or `Open` call on the path

## Dependencies
- REQ-002
- REQ-004
