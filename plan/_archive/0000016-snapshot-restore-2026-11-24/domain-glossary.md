---
title: "Domain Glossary - Snapshot, close all, and restore"
summary: "Definitions of domain terms used within this feature."
status: "active"
version: "0.8.0"
---
# Domain Glossary - Snapshot, close all, and restore

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md) (updated by any agent that introduces a new domain term)
**Feature:** 0000016-snapshot-restore
**Version:** 0.8.0

## Terms

| Term | Definition | Aliases | Used In |
|------|-----------|---------|---------|
| Job | One run that records the running sessions, closes them, and reopens them. | lifecycle job | lifecycle, cli |
| Snapshot | The list of running sessions that the job writes before it closes any. | none | lifecycle |
| Phase | The stage of a job: `snapshotted`, `closed`, `reopening`, or `done`. | none | lifecycle |
| Session state | The progress of one session in a job: `pending`, `closed`, `close-failed`, `reopened`, `reopen-failed`, or `skipped`. | none | lifecycle |
| Job lock | The file `job.lock` that names the pid and the start time of the process that runs a job. | none | lifecycle |
| Stale lock | A job lock whose pid does not run. | none | lifecycle |
| Exactly once | The rule that a restore opens each snapshot session one time, however often the job stops and runs again. | idempotent reopen | lifecycle |
