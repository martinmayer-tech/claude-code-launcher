---
title: "Requirement: REQ-002 - Fast list"
summary: "Fast list."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-002 - Fast list

**Skill:** [plan](../skills/ravintio-plan/SKILL.md)
**Feature:** 0000032-terminal-adapter-real-terminal
**Source:** US-002
**Priority:** must-have

## User Story

As a ccl user with 9 windows open, I list sessions, so that the call ends inside the timeout.

## Functional Requirements
- `list.applescript` reads window ids and ttys in bulk, then titles in one more call.
- The script skips a window that closes during the read.
- `list.applescript` ends within 5 seconds with 9 windows open.

## Acceptance Criteria
- [ ] AC-1: Bulk read
  - Given the list script source
  - When a test inspects it
  - Then it holds no per-window loop that reads a property in its own Apple event
- [ ] AC-2: Time target
  - Given 9 Terminal windows on the MacBook
  - When `time osascript src/terminal/scripts/list.applescript` runs
  - Then it ends in under 5 seconds

## Dependencies
- None.
