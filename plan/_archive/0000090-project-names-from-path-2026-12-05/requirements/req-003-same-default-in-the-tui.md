---
title: "Requirement: REQ-003 - Same default in the TUI"
summary: "The TUI add prompt offers the same default name as ccl project add."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-003 - Same default in the TUI

**Skill:** [plan](../../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000090-project-names-from-path
**Source:** US-003
**Priority:** must-have

## User Story

As a TUI user, I see the same default name in the add prompt, so that both routes agree.

## Functional Requirements
- The name prompt holds the default that `Backend.DefaultName` returns for the typed path.
- The backend expands `~` and makes the path absolute, then applies the REQ-002 rule.
- An empty path or the filesystem root gives an empty name.

## Acceptance Criteria
- [ ] AC-1: prompt text
  - Given a backend that returns `ravintio-zero`
  - When the user enters a folder path in the add prompt
  - Then the name prompt holds `ravintio-zero`
- [ ] AC-2: same rule
  - Given a nested folder written with `~`
  - When the CLI backend builds the default
  - Then it equals the name that `ccl project add` saves

## Dependencies
- REQ-002
