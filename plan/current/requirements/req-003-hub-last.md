---
title: "Requirement: REQ-003 - Hub last"
summary: "The update job closes the hub with the other sessions and reopens it after them."
status: "active"
version: "0.10.0"
---
# Requirement: REQ-003 - Hub last

**Skill:** [plan](../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000018-update-restart
**Source:** US-003
**Priority:** must-have

## User Story

As an operator, I need the job to close the hub and to reopen it last, so that the caller returns after its peers.

## Functional Requirements
- `Job` gains the field `IncludeHub`. When set, `Snapshot` records a running hub entry like any other.
- `Session` gains `Hub`, which `job.json` stores as `hub` and omits when false. An old job file reads as before.
- The reopen phase runs every session that is not the hub first, then every hub session.
- The order holds for `ccl restore`, which reads the `hub` field from the job file.
- `ccl snapshot` keeps its behaviour and leaves the hub out.

## Acceptance Criteria
- [ ] AC-1: The hub closes with the others
  - Given a running hub entry and two running entries
  - When the job snapshots with `IncludeHub`
  - Then all three read `closed` and the hub session carries `hub` true
- [ ] AC-2: The hub reopens last
  - Given a closed job with a hub listed first
  - When the job reopens
  - Then the hub reopens after every other session
- [ ] AC-3: A job file without the field reads
  - Given a step 8 job file with no `hub` field
  - When `ccl restore` reads it
  - Then every session reads as a non-hub session and reopens in list order

## Dependencies
- Step 8 (`lifecycle.Job`).

## Input Validation

- [ ] Input source: the job file and the registry entries
- [ ] Allowed character pattern: `hub` holds a JSON boolean
- [ ] maximum length: none
- [ ] Failure behaviour: a non-boolean `hub` makes the file unreadable, with the existing JSON error
- [ ] Logging policy: no new log line
