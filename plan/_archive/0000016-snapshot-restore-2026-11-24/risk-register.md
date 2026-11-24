---
title: "Risk Register - Snapshot, close all, and restore"
summary: "Technical, operational, and security risks with their mitigations."
status: "active"
version: "0.8.0"
---
# Risk Register - Snapshot, close all, and restore

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md) (updated by any agent that identifies a new risk)
**Feature:** 0000016-snapshot-restore
**Version:** 0.8.0
**Overall Risk Level:** medium

## Risks

| ID | Category | Description | Likelihood | Impact | Mitigation | Status |
|----|----------|------------|------------|--------|-----------|--------|
| R-001 | technical | The job stops after a reopen and before its record, and the next run opens the session twice. | low | medium | `Resume` refuses with `ErrSessionOpen` while the session runs, and the job records `reopened`. A fault test pins it. | open |
| R-002 | operational | Two jobs run together and close or open the same session. | low | high | The lock refuses a second job while its holder runs. | open |
| R-003 | technical | A torn write loses the job file. | low | high | Every write uses a temp file, an `fsync`, and a rename. | open |
| R-004 | operational | A reused pid keeps a stale lock. | low | low | The error names the pid and the start time, so the user can delete the file. | accepted |
| R-005 | technical | A session that cannot close stays running and the job never reopens it. | medium | low | The job reports `close-failed` and exits 1. The session keeps running. | accepted |
| R-006 | security | A job file with a hostile repo path or session id reaches `resume`. | low | medium | The file has mode `0600` in a folder of mode `0700`. `resume` checks the id pattern. | open |

## Assumptions Logged as Risks

| ID | Assumption | Impact if Wrong | Status |
|----|-----------|----------------|--------|
| A-001 | A pid that does not run holds no lock. | A reused pid keeps a stale lock until it ends. | open |
| A-002 | `Resume` returns `ErrSessionOpen` while the session runs. | A stop between the reopen and the write could open a session twice. | open |
