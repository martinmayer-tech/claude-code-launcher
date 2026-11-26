---
title: "Requirement: REQ-004 - Doctor fix names the failure"
summary: "Doctor fix names the failure."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-004 - Doctor fix names the failure

**Skill:** [plan](../skills/ravintio-plan/SKILL.md)
**Feature:** 0000032-terminal-adapter-real-terminal
**Source:** US-004
**Priority:** must-have

## User Story

As a ccl user, I read a FAIL line, so that the fix matches the failure.

## Functional Requirements
- A denied grant keeps the Automation fix.
- A timeout gets a fix that names the timeout and the denied grant as possible causes.
- Any other failure gets a fix that names an unexpected output and shows the raw error.

## Acceptance Criteria
- [ ] AC-1: Timeout fix
  - Given an error that wraps `ErrTimeout`
  - When `fixFor` runs
  - Then the text names a timeout and a denied grant
- [ ] AC-2: Other failure fix
  - Given any other error
  - When `fixFor` runs
  - Then the text no longer says to open Terminal by hand

## Dependencies
- None.
