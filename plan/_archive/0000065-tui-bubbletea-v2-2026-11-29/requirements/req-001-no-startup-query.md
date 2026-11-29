---
title: "Requirement: REQ-001 - No start-up terminal query"
summary: "No ccl command waits on a terminal colour query at start-up."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-001 - No start-up terminal query

**Skill:** [plan](../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000065-tui-bubbletea-v2
**Source:** US-001
**Priority:** must-have

## User Story

As a launcher user, I run any `ccl` command in a terminal that doesn't answer colour queries, so that the command starts at once.

## Functional Requirements
- The `tui` package imports the v2 modules `charm.land/bubbletea/v2`, `charm.land/lipgloss/v2`, and `charm.land/bubbles/v2`. No v1 module stays in `go.mod`.
- `ccl --help` and `ccl project list` finish in under 0.5 seconds in a silent pseudo terminal. The baseline is 5.02 seconds.
- If the build still queries the terminal, `ccl tui` starts a second binary `ccl-tui`, and `ccl install` places and signs it beside `ccl`.

## Acceptance Criteria
- [ ] AC-1: No v1 module
  - Given the repo after the port
  - When a test reads `go.mod` and the Go imports
  - Then no `github.com/charmbracelet/bubbletea`, `lipgloss`, or `bubbles` path appears
- [ ] AC-2: Fast start-up
  - Given a silent pseudo terminal
  - When a timing run starts `ccl --help` and `ccl project list`
  - Then each finishes in under 0.5 seconds

## Dependencies
- none
