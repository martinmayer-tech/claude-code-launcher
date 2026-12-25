---
title: "Requirement: REQ-002 - An exited row returns for its own session"
summary: "Reconcile returns an exited row to live when a live process on its tty has a session file with the row's own id."
status: "active"
version: "0.1.0"
---
# Requirement: REQ-002 - An exited row returns for its own session

**Feature:** 0000137-live-sessions-stay-listed
**Source:** US-002
**Priority:** must-have

## User Story

As a ccl user, I see every live session, so that a wrong `exited` row never hides one.

## Functional Requirements
- An `exited` row has a session id and a tty. A session file for a live claude pid on that tty names the same id. `Reconcile` then gives the row `running`, or `waiting` when its state says so.
- A session file on that tty with a different id leaves the row `exited` and its id unchanged (feature 0000130, REQ-002 AC-3).
- If two `exited` rows qualify for one id, only the row with the latest `updatedAt` returns. The other stays `exited`.

## Acceptance Criteria
- [ ] AC-1: the row returns
  - Given an exited entry for X on a tty
  - And a session file for a claude pid on that tty that names X
  - When the registry reconciles
  - Then the entry holds X and reads running
- [ ] AC-2: a reused tty
  - Given an exited entry for X on a tty
  - And a session file for a claude pid on that tty that names Y
  - When the registry reconciles
  - Then the entry holds X and reads exited
- [ ] AC-3: two rows hold the id
  - Given two exited entries for X on the same tty, one updated later
  - And a session file for a claude pid on that tty that names X
  - When the registry reconciles
  - Then only the later entry reads running

## Dependencies
- none
