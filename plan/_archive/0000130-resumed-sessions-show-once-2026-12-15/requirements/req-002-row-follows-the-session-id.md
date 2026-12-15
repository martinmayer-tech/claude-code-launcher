---
title: "Requirement: REQ-002 - The row follows the session id"
summary: "Reconcile stores the session id from the session file on the entry's tty and keeps the entry live."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-002 - The row follows the session id

**Feature:** 0000130-resumed-sessions-show-once
**Source:** US-002
**Priority:** must-have

## User Story

As a user, I resume inside a ccl window, so that status, waiting time, and `ccl resume` use the current conversation.

## Functional Requirements
- A live entry has a session id. A session file for a claude pid on its tty names another id. `Reconcile` then stores that id.
- A live entry whose command line no longer names its stored id stays live while such a file exists.
- The waiting status then comes from the stored id.
- An entry that reads `exited`, or a tty with no matching file, never takes an id.

## Acceptance Criteria
- [ ] AC-1: the id follows
  - Given a running entry for X on a tty, with a claude command line for X
  - And a session file for a pid on that tty that names Y
  - When the registry reconciles
  - Then the entry holds Y and reads running
- [ ] AC-2: a second resume
  - Given the entry now holds Y, and the command line still names X, and a file names Z
  - When the registry reconciles
  - Then the entry holds Z and reads running
- [ ] AC-3: an exited entry
  - Given an exited entry and a file for a claude pid on its tty
  - When the registry reconciles
  - Then the entry keeps its id and reads exited

## Dependencies
- REQ-001
