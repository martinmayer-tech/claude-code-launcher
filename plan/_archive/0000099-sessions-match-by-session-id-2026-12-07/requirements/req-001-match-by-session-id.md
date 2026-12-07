---
title: "Requirement: REQ-001 - match by session id"
summary: "Reconcile counts an entry as running only when a claude command line on its tty holds the entry's session id."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-001 - match by session id

**Feature:** 0000099-sessions-match-by-session-id
**Source:** US-001
**Priority:** must-have

## User Story

As a `ccl` user, I see a session as running only when its own `claude` runs, so that no false entry shows.

## Functional Requirements

- If an entry has a session id, a command line on its tty counts only when it runs `claude` with that id.
- The id matches as a whole token after `--session-id`, `--resume`, or `-r`, or in the `--session-id={id}` and `--resume={id}` forms.
- If the tty holds `claude` with another id, the entry reads `exited`.
- If an entry has no session id, any command line that contains `claude` counts, as before.

## Acceptance Criteria

- [ ] AC-1: a reused tty does not keep a stale entry running
  - Given two entries on one tty, and `claude --session-id b` runs on it
  - When the registry reconciles
  - Then the entry with id `b` reads `running` and the other reads `exited`
- [ ] AC-2: an entry with no session id keeps the old rule
  - Given an entry with no session id, and `claude` runs on its tty
  - When the registry reconciles
  - Then the entry reads `running`
- [ ] AC-3: an id that only starts like another does not match
  - Given an entry with id `abc`, and `claude --session-id abcd` runs on its tty
  - When the registry reconciles
  - Then the entry reads `exited`

## Input Validation

- [ ] Input source: command lines from `ps`
- [ ] Allowed pattern: the id must match a whole token
- [ ] Failure behaviour: no match gives `exited`
