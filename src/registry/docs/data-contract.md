---
title: "Data Contract: registry"
summary: "Defines the schema of sessions.json, the file that the registry component owns."
status: "active"
version: "0.3.0"
---
# Data Contract - registry

**Skill:** [plan](../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Component:** registry
**Feature:** 0000006-session-registry
**Owner:** registry
**Schema Version:** 1.0.0

> This is the authoritative schema definition for this component's data.

## Files

### sessions.json

Path: `~/Library/Application Support/ccl/sessions.json`. The folder has mode `0700` and the file has mode `0600`. A second file, `sessions.lock`, holds the `flock` lock and no data.

Top level:

| Field | Type | Nullable | Default | Constraints |
|-------|------|----------|---------|------------|
| schemaVersion | integer | no | 1 | Must equal 1. Any other value fails the load. |
| sessions | array of entry | no | `[]` | Names are unique. |

Entry:

| Field | Type | Nullable | Default | Constraints |
|-------|------|----------|---------|------------|
| name | string | no | none | Unique key. Not empty. |
| repoPath | string | no | `""` | Absolute path of the repo. |
| sessionId | string | no | `""` | The Claude Code session id. |
| windowId | string | no | `""` | The Terminal window id. |
| tty | string | no | `""` | Such as `/dev/ttys003`. |
| status | string | no | `unknown` | One of `running`, `waiting`, `window-lost`, `exited`, `unknown`. |
| remoteControl | boolean | no | `false` | True when the session started with Remote Control on. A missing field reads as false. |
| endedAtRestart | boolean | no | `false` | True when the last boot ended the session. A missing field reads as false. |
| createdAt | string | no | set by `Add` | RFC 3339 UTC. |
| updatedAt | string | no | set by each change | RFC 3339 UTC. |

The `hub` field no longer exists. A reader ignores a `hub` key in an old file, and the next write drops it. An old entry with `"hub": true` loads as an ordinary session.

**Indexes:**
- The registry sorts entries by `name` when it lists them.

**Relationships:**
- none

## Invariants

- Only the registry component writes the file.
- Each write replaces the whole file through a temp file and a rename.
- A file with another `schemaVersion` stays unchanged.

## Migration History

| ID | Version | Description | Status | Destructive |
|----|---------|------------|--------|------------|
| M-001 | 1.0.0 | Initial schema (approved by the initiative chart, step 3) | applied | no |
| M-002 | 1.0.0 | Optional `remoteControl` field | approved (initiative chart) | no |
| M-004 | 1.0.0 | Add the `waiting` status value. See `migrations/proposed-waiting-status.md` | approved (initiative chart) | no |
| M-005 | 1.0.0 | Optional `endedAtRestart` field. See `migrations/proposed-ended-at-restart.md` | approved (initiative chart) | no |
| M-003 | 1.0.0 | Remove the `hub` field. See `migrations/proposed-remove-hub-field.md` (approved by the human, 2026-11-28, step 5 of initiative 0000041) | applied | yes |
