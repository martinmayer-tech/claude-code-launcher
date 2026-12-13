---
title: "Requirement: REQ-002 - Reopen the marked sessions"
summary: "R and ccl restore reopen each flagged session once."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-002 - Reopen the marked sessions

**Feature:** 0000121-reopen-sessions-after-a-restart
**Source:** US-002
**Priority:** must-have

## User Story

As a developer, I want to press `R` or run `ccl restore`, so that every marked session reopens.

## Functional Requirements
- If a snapshot job waits, `R` and `ccl restore` restore it as now.
- Otherwise each flagged session resumes with its session id, in the project whose folder equals its `repoPath`.
- A successful resume clears the flag. A session that already runs also loses the flag.
- A session with no session id or no matching project stays flagged. The output names it, and the others still reopen.
- The reopen runs under the job lock.
- At the first load, the status line reads `{n} sessions ended at the last restart. Press R to reopen them.`
- The TUI ignores `R` while a restore runs.

## Acceptance Criteria
- [ ] AC-1: One reopen for each flagged session
  - Given two flagged entries and no snapshot job
  - When the developer reopens twice
  - Then resume runs once for each entry, and the second call runs none
- [ ] AC-2: A failure leaves the others
  - Given one flagged entry with no matching project and one with a project
  - When the developer reopens
  - Then the second reopens, and the first stays flagged, and the output names it
- [ ] AC-3: The TUI offers the reopen
  - Given a first load with flagged sessions
  - When the lists arrive
  - Then the status line names the count and `R`

## Dependencies
- REQ-001, `resume`, `lifecycle`, `cli`, and `tui`
