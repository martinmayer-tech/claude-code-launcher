---
title: "Requirement: REQ-007 - Background request after start"
summary: "The TUI asks for the background colour after it starts."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-007 - Background request after start

**Skill:** [plan](../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000080-colourful-tui
**Source:** US-001
**Priority:** must-have

## User Story

As a launcher user, I want the TUI to ask my terminal for its background colour only after it starts, so that `ccl --help` stays fast.

## Functional Requirements
- `Init` batches `tea.RequestBackgroundColor`.
- No package `init` and no `New` call queries the terminal.
- `tui.Run` takes the version, and `src/cli/tui.go` passes `Version`.

## Acceptance Criteria
- [ ] AC-1: Request after start
  - Given a new model
  - When a test runs `Init` and reads its messages
  - Then one message asks for the background colour
- [ ] AC-2: No init query
  - Given the `src/tui` source files
  - When a test scans them for a `func init`
  - Then none holds one
- [ ] AC-3: Help timing
  - Given a built `ccl` binary and a silent pseudo terminal
  - When a timing run starts `ccl --help`
  - Then it ends in under 0.5 seconds

## Dependencies
- none
