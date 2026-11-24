---
title: "Scope - Snapshot, close all, and restore"
summary: "Defines explicit boundaries of what is in scope and out of scope."
status: "active"
version: "0.8.0"
---
# Scope - Snapshot, close all, and restore

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000016-snapshot-restore
**Version:** 0.8.0

## In Scope

- The `lifecycle` component, with `job.json` and `job.lock`.
- The phases `snapshotted`, `closed`, `reopening`, and `done`, each written atomically.
- The lock with a pid and a start time, and the takeover of a stale lock.
- `ccl snapshot [--json]` and `ccl restore [--json]`.
- A skip with a report for a missing repo folder.
- Fault-injection tests that stop the job after each phase.

## Out of Scope

- The update and the restart as a launchd job. Step 9 owns them.
- The hub session and its restart. Steps 10 and 11 own them.
- A change to how `close` or `resume` work.
- A retry of a close that failed.

## Deferred

Nothing deferred.
