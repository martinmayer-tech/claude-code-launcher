---
title: "Data Contract: lifecycle"
summary: "Defines the schema of job.json and job.lock, the files that the lifecycle component owns."
status: "active"
version: "0.8.0"
---
# Data Contract - lifecycle

**Skill:** [plan](../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Component:** lifecycle
**Feature:** 0000016-snapshot-restore
**Owner:** lifecycle
**Schema Version:** 1.0.0

> This is the authoritative schema definition for this component's data.

## Files

### job.json

Path: `~/Library/Application Support/ccl/job.json`. The folder has mode `0700` and the file has mode `0600`.

Top level:

| Field | Type | Nullable | Default | Constraints |
|-------|------|----------|---------|------------|
| schemaVersion | integer | no | 1 | Must equal 1. Any other value fails the load. |
| phase | string | no | `snapshotted` | One of `snapshotted`, `closed`, `reopening`, `done`. |
| startedAt | string | no | set at snapshot | RFC 3339 UTC. |
| updatedAt | string | no | set by each write | RFC 3339 UTC. |
| sessions | array of session | no | `[]` | Names are unique. |

Session:

| Field | Type | Nullable | Default | Constraints |
|-------|------|----------|---------|------------|
| name | string | no | none | The registry name. Unique key. |
| repoPath | string | no | none | Absolute path of the repo. |
| sessionId | string | no | none | The Claude Code session id. |
| state | string | no | `pending` | One of `pending`, `closed`, `close-failed`, `reopened`, `reopen-failed`, `skipped`. |
| detail | string | no | `""` | The error text or the skip reason. |

### job.lock

Path: `~/Library/Application Support/ccl/job.lock`. The file has mode `0600`. It exists only while a job runs.

| Field | Type | Nullable | Default | Constraints |
|-------|------|----------|---------|------------|
| pid | integer | no | none | The process id of the job. |
| startedAt | string | no | set at creation | RFC 3339 UTC. |

**Indexes:**
- none

**Relationships:**
- A session copies the `name`, `repoPath`, and `sessionId` of a `sessions.json` entry. The job never writes that file.

## Invariants

- Only the lifecycle component writes these files.
- Each write replaces the whole `job.json` through a temp file, an `fsync`, and a rename.
- A file with another `schemaVersion` stays unchanged.
- The job writes a phase or a session state before it takes the next action.

## Migration History

| ID | Version | Description | Status | Destructive |
|----|---------|------------|--------|------------|
| M-001 | 1.0.0 | Initial schema (approved by the initiative chart, step 8) | applied | no |
