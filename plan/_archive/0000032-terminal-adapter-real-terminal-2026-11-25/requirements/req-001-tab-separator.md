---
title: "Requirement: REQ-001 - Tab separator"
summary: "Tab separator."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-001 - Tab separator

**Skill:** [plan](../skills/ravintio-plan/SKILL.md)
**Feature:** 0000032-terminal-adapter-real-terminal
**Source:** US-001
**Priority:** must-have

## User Story

As a ccl user, I open a session, so that ccl reads the window id and tty from real Terminal.

## Functional Requirements
- `open.applescript` and `list.applescript` join fields with `character id 9`.
- The parser rejects output that holds the word `tab` in place of a tab character.

## Acceptance Criteria
- [ ] AC-1: Scripts write a tab character
  - Given the script source
  - When a test reads the field joiner
  - Then the source uses `character id 9` and never the bare word `tab`
- [ ] AC-2: Parser rejects the word tab
  - Given osascript output "999tab/dev/ttys001"
  - When `Open` parses it
  - Then it returns the error "unexpected osascript output"

## Dependencies
- None.
