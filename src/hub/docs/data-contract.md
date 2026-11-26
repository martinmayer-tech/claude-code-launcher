---
title: "Data Contract: hub"
summary: "Defines the schema of hub-health.json, the file that the hub component owns."
status: "active"
version: "0.11.0"
---
# Data Contract - hub

**Skill:** [plan](../../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Component:** hub
**Feature:** 0000022-hub-supervisor
**Owner:** hub
**Schema Version:** 1.0.0

> This is the authoritative schema definition for this component's data.

## Files

### hub-health.json

Path: `~/Library/Application Support/ccl/hub-health.json`. The folder has mode `0700` and the file has mode `0600`. The writer uses a temp file and a rename.

| Field | Type | Nullable | Default | Constraints |
|-------|------|----------|---------|------------|
| schemaVersion | integer | no | 1 | Must equal 1. Any other value counts as an empty history. |
| state | string | no | `ok` | `ok` or `stopped`. The supervisor writes `stopped` after 3 starts inside the backoff window with no hub running. Only `ccl hub start` clears it. |
| detail | string | no | `""` | The fix text, `ccl hub start`, when the state reads `stopped`. Empty otherwise. |
| updatedAt | string | no | set by each write | RFC 3339 UTC. |
| starts | array of string | no | `[]` | RFC 3339 UTC times of recent starts, oldest first. The writer drops times older than 10 minutes. |

The reader stops at 64 KiB. A missing, unreadable, oversized, or foreign-version file counts as an empty history, and the next write replaces it. The file holds no token and no URL.

### com.ccl.hub-supervisor.plist

Path: `~/Library/LaunchAgents/com.ccl.hub-supervisor.plist`. The file has mode `0600`. It holds the label, the arguments `{ccl} hub ensure`, `RunAtLoad`, `StartInterval` 60, `HOME`, `PATH`, and the log path.

## Ownership

| Data | Owner | Other components |
|------|-------|------------------|
| `hub-health.json` | hub | none |
| The plist | hub | none |
| `job.lock`, `job.json` | lifecycle | `hub` takes the lock and reads the phase through `TakeLock` and `JobOpen`. |

## Migrations

`src/hub/docs/migrations/proposed-hub-health-file.md` records the new file. The chart's fallback for unpredicted additive changes approved it.
