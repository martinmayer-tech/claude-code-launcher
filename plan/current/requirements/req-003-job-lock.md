---
title: "Requirement: REQ-003 - Respect the update lock"
summary: "ensure takes the lifecycle lock and skips while a job holds it or a job is open."
status: "active"
version: "0.11.0"
---
# Requirement: REQ-003 - Respect the update lock

**Skill:** [plan](../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000022-hub-supervisor
**Source:** US-003
**Priority:** must-have

## User Story

As an operator, I want the supervisor to skip while an update job runs, so that it never races the update.

## Functional Requirements
- `lifecycle.TakeLock` takes `job.lock` for the current process. It returns `ErrLocked` while a live process holds the lock. It takes over a stale lock.
- `lifecycle.JobOpen` reports true when `job.json` holds a phase other than `done`. A missing file reports false.
- `Ensure` takes the lock first and releases it on return.
- If the lock returns `ErrLocked`, `Ensure` opens nothing and reports the action `skipped` with the reason `update job running`. `ccl hub ensure` exits 0.
- If `JobOpen` reports true, `Ensure` opens nothing and reports `skipped` with the reason `a job is open`. `ccl hub ensure` exits 0.
- A skip records no start and changes no state in `hub-health.json`.

## Acceptance Criteria
- [ ] AC-1: A held lock skips
  - Given a lock that another live process holds
  - When `Ensure` runs
  - Then the fake terminal opens no window and the result reports `skipped` with `update job running`
- [ ] AC-2: An open job skips
  - Given a `job.json` with the phase `reopening`
  - When `Ensure` runs
  - Then the fake terminal opens no window and the result reports `skipped` with `a job is open`
- [ ] AC-3: The lock calls
  - Given a fresh folder, a live lock, and a stale lock
  - When `TakeLock` and `JobOpen` run
  - Then `TakeLock` succeeds on a fresh or stale lock and fails with `ErrLocked` on a live one, and `JobOpen` reads the phase

## Dependencies
- REQ-001.

## Input Validation

- [ ] Input source: none. The values come from `job.lock` and `job.json`.
- [ ] Allowed character pattern: not applicable
- [ ] maximum length: the job file reader keeps its 1 MiB cap
- [ ] Failure behaviour: return the read error from `JobOpen`
- [ ] Logging policy: none
