---
title: "Requirement: REQ-001 - Job state and lock"
summary: "The job file records each phase atomically, and a lock with a pid and start time keeps two jobs apart."
status: "active"
version: "0.8.0"
---
# Requirement: REQ-001 - Job state and lock

**Skill:** [plan](../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000016-snapshot-restore
**Source:** US-001
**Priority:** must-have

## User Story

As a maintainer, I need a job file and a lock, so that a stopped job finishes and two jobs never run together.

## Functional Requirements
- The job file `job.json` sits in the registry folder. It holds `schemaVersion` 1, `phase`, `startedAt`, `updatedAt`, and `sessions`.
- The phases run in order: `snapshotted`, `closed`, `reopening`, and `done`.
- Each write goes through a temp file, an `fsync`, and a rename. The folder has mode `0700` and the file has mode `0600`.
- The job writes each phase before it takes the next action.
- A file with another `schemaVersion` fails the load with `ErrSchemaVersion` and stays unchanged.
- The lock file `job.lock` holds the pid and the start time as JSON. The job creates it with `O_EXCL`.
- A live holder gives `ErrLocked`, and the message names the pid and the start time.
- A lock whose pid does not run is stale. The job removes it and takes the lock.
- The job releases the lock when it ends, and also after a failure.

## Acceptance Criteria
- [ ] AC-1: Atomic phase write
  - Given a fault between the temp write and the rename
  - When the job saves a phase
  - Then the old file stays whole and holds the earlier phase
- [ ] AC-2: Live lock refuses
  - Given a lock that names a running pid
  - When a second job starts
  - Then it returns `ErrLocked` with the pid and the start time, and it changes nothing
- [ ] AC-3: Stale lock gives way
  - Given a lock that names a pid that does not run
  - When a job starts
  - Then the job takes the lock, runs, and releases it

## Dependencies
- Step 3 (`registry.DefaultDir`).

## Input Validation

- [ ] Input source: the job file and the lock file on disk
- [ ] Allowed character pattern: JSON that decodes into the job and lock types
- [ ] maximum length: 1 MiB for the job file
- [ ] Failure behaviour: exit 1 with the error
- [ ] Logging policy: the error text names the file once
