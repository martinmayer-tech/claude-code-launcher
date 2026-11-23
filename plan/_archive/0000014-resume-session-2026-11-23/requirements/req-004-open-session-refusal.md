---
title: "Requirement: REQ-004 - Open-session refusal"
summary: "A session that is still open never resumes a second time."
status: "active"
version: "0.4.0"
---
# Requirement: REQ-004 - Open-session refusal

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000014-resume-session
**Source:** US-004
**Priority:** must-have

## User Story

As an operator, I get an error when the session is still open, so that I never run it twice.

## Functional Requirements
- A session counts as open when a process list holds a `claude` command line that names the session id.
- A session also counts as open when a registry entry holds its id and a tty, and `claude` runs on that tty.
- If the session is open, `Resume` returns `ErrSessionOpen`, opens no window, and the command exits 1.
- The error message names the registry entry or the tty when it knows one.
- If a check fails to run, `Resume` returns that error and opens no window.

## Acceptance Criteria
- [ ] AC-1: Open by process
  - Given a process list with `claude --resume abc-123`
  - When the operator resumes `abc-123`
  - Then the command exits 1 and the fake terminal opened no window
- [ ] AC-2: Open by registry tty
  - Given a registry entry with the id and a tty that runs `claude`
  - When the operator resumes that id
  - Then the command exits 1 and names the entry
- [ ] AC-3: Closed session
  - Given a registry entry whose tty runs no `claude`
  - When the operator resumes that id
  - Then the resume succeeds and updates the entry

## Dependencies
- REQ-003
