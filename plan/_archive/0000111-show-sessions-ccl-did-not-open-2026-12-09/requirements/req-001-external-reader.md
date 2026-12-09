---
title: "Requirement: REQ-001 - external reader"
summary: "The registry component reads the live session files of Claude Code and returns the sessions that no entry holds."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-001 - external reader

**Feature:** 0000111-show-sessions-ccl-did-not-open
**Source:** US-001
**Priority:** must-have

## User Story

As a `ccl` user, I want the registry to read the live session files of Claude Code. Then `ccl` knows each live session, whoever opened it.

## Functional Requirements

- `registry.External` holds `PID`, `SessionID`, `CWD`, and `Status`.
- `Registry.External()` reads `~/.claude/sessions/*.json` and decodes only `pid`, `sessionId`, `cwd`, and `status`.
- It skips a file that does not decode, a file with an empty `sessionId` or `cwd`, and a file whose `pid` is not alive.
- It skips a session whose id a registry entry holds.
- The status is `waiting` when the file says `waiting`, and `running` otherwise.
- The result is in pid order. A missing folder gives an empty result and no error.
- The reader never writes `sessions.json` or any session file.

## Acceptance Criteria

- [ ] AC-1: live files give external sessions
  - Given a session folder with two live files and one file of a dead pid
  - When `External()` runs
  - Then it returns the two live sessions in pid order
- [ ] AC-2: registered sessions drop out
  - Given a live file whose session id an entry holds
  - When `External()` runs
  - Then the result leaves that session out
- [ ] AC-3: only four fields reach the result
  - Given a file that holds `status` `waiting` and extra fields
  - When `External()` runs
  - Then the session reads `waiting` and holds no other field

## Input Validation

- [ ] Input source: the files in `~/.claude/sessions`
- [ ] Allowed pattern: JSON with a positive integer `pid` and non-empty `sessionId` and `cwd`
- [ ] Failure behaviour: skip the file
