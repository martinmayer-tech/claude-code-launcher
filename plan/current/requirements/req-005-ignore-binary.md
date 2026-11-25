---
title: "Requirement: REQ-005 - Ignore the binary"
summary: "Ignore the binary."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-005 - Ignore the binary

**Skill:** [plan](../skills/ravintio-plan/SKILL.md)
**Feature:** 0000032-terminal-adapter-real-terminal
**Source:** US-005
**Priority:** should-have

## User Story

As a ccl developer, I build ccl in the repo root, so that git ignores the binary.

## Functional Requirements
- `.gitignore` holds the line `/ccl`.

## Acceptance Criteria
- [ ] AC-1: Binary ignored
  - Given a built `ccl` file in the repo root
  - When `git check-ignore ccl` runs
  - Then it exits 0

## Dependencies
- None.
