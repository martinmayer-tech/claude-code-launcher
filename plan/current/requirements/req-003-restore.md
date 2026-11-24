---
title: "Requirement: REQ-003 - Restore"
summary: "ccl restore finishes any open job and reopens each recorded session exactly once."
status: "active"
version: "0.8.0"
---
# Requirement: REQ-003 - Restore

**Skill:** [plan](../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000016-snapshot-restore
**Source:** US-003
**Priority:** must-have

## User Story

As an operator, I run `ccl restore`, so that every recorded session reopens exactly once, and an interrupted job finishes.

## Functional Requirements
- The command takes no argument. Any argument exits 2.
- With no job file, or a job in the phase `done`, the command prints that no job waits and exits 0.
- In the phase `snapshotted`, the command closes each `pending` session first. It then moves on.
- The job writes the phase `reopening`, then reopens each session in the state `closed` or `reopen-failed` with the `resume` call. The call passes the repo path, the session id, and the registry name.
- A session whose repo folder is missing gets the state `skipped` with the detail `repo missing`. The job reports it and does not count it as a failure.
- A reopen that succeeds gets the state `reopened`. A reopen that fails with `ErrSessionOpen` also gets `reopened`, because the session already runs. Any other failure gets `reopen-failed` and the error, and the job continues.
- The job writes the state of each session right after its call, before the next session.
- The job writes `done` only when no session sits in `pending`, `closed`, or `reopen-failed`. Otherwise it stays in `reopening` and the command exits 1.
- A session in `reopened`, `skipped`, or `close-failed` never gets a call.

## Acceptance Criteria
- [ ] AC-1: Stop after any phase
  - Given a job that a fault stops after each phase in turn
  - When the operator runs `ccl restore` again
  - Then each snapshot session reopens exactly once and the job reads `done`
- [ ] AC-2: Stop between the reopen and the record
  - Given a fault after a successful reopen and before its state write
  - When the operator runs `ccl restore` again
  - Then the session opens once in total and reads `reopened`
- [ ] AC-3: Missing repo and failed reopen
  - Given one session with no repo folder and one whose reopen fails
  - When the operator runs `ccl restore`
  - Then the first reads `skipped`, the second reads `reopen-failed`, the job stays in `reopening`, and the exit code is 1

## Dependencies
- REQ-001 and REQ-002, and step 7 (`resume.Resumer`).

## Input Validation

- [ ] Input source: the command line and the job file
- [ ] Allowed character pattern: no argument
- [ ] maximum length: none
- [ ] Failure behaviour: exit 2 for an argument, exit 1 for any failure
- [ ] Logging policy: the error text repeats a session name once, quoted
