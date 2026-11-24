---
title: "Requirement: REQ-002 - Snapshot and close"
summary: "ccl snapshot records every running session except the hub and closes each one."
status: "active"
version: "0.8.0"
---
# Requirement: REQ-002 - Snapshot and close

**Skill:** [plan](../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000016-snapshot-restore
**Source:** US-002
**Priority:** must-have

## User Story

As an operator, I run `ccl snapshot`, so that the job records and closes every running session except the hub.

## Functional Requirements
- The command takes no argument. Any argument exits 2.
- The job reconciles the registry first. It records each entry that reads `running` and has no `Hub` flag, in name order, with its repo path and session id.
- The job writes the phase `snapshotted` with every session in the state `pending`, then closes each session with the `close` call.
- A session that closes gets the state `closed`. A session whose close fails gets `close-failed` and the error. It keeps running, and the job continues.
- The job writes the phase `closed` after every session left `pending`.
- A job file in any phase except `done` refuses a new snapshot with `ErrJobOpen`. A `done` file gives way to the new job.
- The command prints each result and exits 1 if any close failed. The JSON form prints `{"phase","sessions":[{"name","state","detail"}]}`.

## Acceptance Criteria
- [ ] AC-1: Hub and stopped sessions stay out
  - Given a running entry, a hub entry, and an `exited` entry
  - When the operator runs `ccl snapshot`
  - Then the job records only the running entry and closes it
- [ ] AC-2: A close failure continues
  - Given three running entries and a close that fails for the first
  - When the operator runs `ccl snapshot`
  - Then the other two read `closed`, the first reads `close-failed`, and the exit code is 1
- [ ] AC-3: An open job refuses
  - Given a job file in the phase `closed`
  - When the operator runs `ccl snapshot`
  - Then the command returns `ErrJobOpen` and closes nothing

## Dependencies
- REQ-001 (the job file and the lock), step 6 (`sessions.Closer`), and step 3 (`registry.Reconcile`).

## Input Validation

- [ ] Input source: the command line and the registry entries
- [ ] Allowed character pattern: no argument
- [ ] maximum length: none
- [ ] Failure behaviour: exit 2 for an argument, exit 1 for any refusal or failure
- [ ] Logging policy: the error text repeats a session name once, quoted
