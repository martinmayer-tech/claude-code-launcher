---
title: "Requirement: REQ-001 - Hide a session file on a ccl row's tty"
summary: "External hides a session file whose process runs on the tty of a live ccl entry."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-001 - Hide a session file on a ccl row's tty

**Feature:** 0000130-resumed-sessions-show-once
**Source:** US-001
**Priority:** must-have

## User Story

As a user, I resume a conversation inside a ccl window, so that `ccl list` shows one row.

## Functional Requirements
- A new `PIDProber` interface returns the tty and command line of one pid.
- `External` hides a session file when its pid runs claude on the tty of an entry whose stored status is live.
- A failed probe, an empty tty, or a command line that does not run claude leaves the file external.
- The probe passes the pid to `ps` as an integer argument.

## Acceptance Criteria
- [ ] AC-1: one row after a resume
  - Given an entry for session X on a tty, and a session file for a pid on that tty that names Y
  - When the caller lists external sessions
  - Then the list holds no session
- [ ] AC-2: a session on another tty
  - Given a session file for a pid on no entry's tty
  - When the caller lists external sessions
  - Then the list holds that session
- [ ] AC-3: a failed probe
  - Given a probe that returns an error
  - When the caller lists external sessions
  - Then the list holds the session

## Dependencies
- none
