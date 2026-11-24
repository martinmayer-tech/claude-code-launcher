---
title: "Requirement: REQ-003 - Close all sessions"
summary: "ccl close --all closes every session except the hub and reports each result."
status: "active"
version: "0.7.0"
---
# Requirement: REQ-003 - Close all sessions

**Skill:** [plan](../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000012-list-close-sessions
**Source:** US-003
**Priority:** must-have

## User Story

As an operator, I run `ccl close --all`, so that every session except the hub exits.

## Functional Requirements
- `ccl close --all` takes no name. A name together with `--all`, or neither, exits 2.
- The command closes each entry in name order with the REQ-002 timeline.
- The command skips an entry with `Hub` set, and reports it as `skipped: hub`.
- The command skips an entry that already reads `exited`, and reports it as `skipped: exited`.
- A failure does not stop the run. The command closes the rest, then exits 1 if any session failed.
- The JSON form prints `{"results":[{"name","ok","method","error"}]}`.

## Acceptance Criteria
- [ ] AC-1: Hub stays open
  - Given three running entries and one of them holds `Hub`
  - When the operator runs `ccl close --all`
  - Then two windows close and the hub window and entry stay unchanged
- [ ] AC-2: A failure does not stop the run
  - Given three running entries and a wrong process on the first tty
  - When the operator runs `ccl close --all`
  - Then the other two close, the first reports its error, and the exit code is 1
- [ ] AC-3: Exited entries skip
  - Given one `exited` entry and one running entry
  - When the operator runs `ccl close --all --json`
  - Then the result holds `skipped: exited` for the first and a close for the second

## Dependencies
- REQ-002 (the close timeline).
