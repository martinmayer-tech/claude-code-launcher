---
title: "ADR 0000012: A job file makes the reopen run exactly once"
summary: "The lifecycle job writes each phase and each session state to job.json before the next action, and it treats ErrSessionOpen as a reopen that already happened."
status: "proposed"
component: "lifecycle"
version: "0.8.0"
---
# ADR-0000012 - A job file makes the reopen run exactly once

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000016-snapshot-restore
**Component:** lifecycle
**File:** `docs/adr/0000012-job-file-and-exactly-once-reopen.md`
**Date:** 2026-11-24

## Context

Restart, update, and reboot close every session and reopen it later. The process that runs the job can stop at any point. A reboot is the clearest case. A second run must finish the job and must never open a session twice.

## Decision

The new `lifecycle` component owns `job.json` and `job.lock` in the registry folder. A job moves through the phases `snapshotted`, `closed`, `reopening`, and `done`. It writes each phase, and each session state, through a temp file, an `fsync`, and a rename before the next action.

A restore reads the file and finishes the phases that remain. Before it calls `Resume`, it skips any session that reads `reopened`. If the process stopped after a reopen and before the write, `Resume` returns `ErrSessionOpen`. The job then records `reopened` and opens nothing.

A lock file with the pid and the start time keeps two jobs apart. The job removes a lock whose pid does not run.

## Alternatives Considered

| Alternative | Pros | Cons | Why Rejected |
|-------------|------|------|-------------|
| Keep the snapshot in memory | No file | A stop loses every session | The job must survive a reboot. |
| Reuse `sessions.json` for job state | One file | Two owners write one file | One component owns each piece of data. |
| Use `flock` for the lock | The kernel frees it on exit | It holds no pid or start time | The backlog entry asks for both. |
| Reopen without a state check | Fewer writes | A rerun opens a session twice | It breaks the exactly-once rule. |

## Affected Components

| Component | Impact |
|-----------|--------|
| lifecycle | New. Owns the job file, the lock, and the phases. |
| cli | Registers `ccl snapshot` and `ccl restore`. |
| sessions | Supplies `Close`. Unchanged. |
| resume | Supplies `Resume`. Unchanged. |

## Consequences

**Positive:**
- A job that stops at any point finishes on the next run.
- Tests cover every stop point with fakes and no real window.

**Negative:**
- The rule depends on `Resume` refusing while the session runs.
- A reused pid can keep a stale lock until the user deletes the file.

**Risks:**
- A change to the `ErrSessionOpen` check in `resume` breaks the rule. A fault test pins it.

## Related ADRs

- ADR-0000003 - related-to (the registry owns `sessions.json`)
- ADR-0000008 - related-to (the resume retry)
- ADR-0000011 - related-to (the close that the job calls)
