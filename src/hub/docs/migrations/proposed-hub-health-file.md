---
title: "Migration proposal: hub-health.json"
summary: "A new additive file, hub-health.json, that records the hub state and recent start times."
status: "approved (initiative chart fallback)"
component: "hub"
version: "0.11.0"
---
# Migration proposal: hub-health.json

**Component:** hub
**Feature:** 0000022-hub-supervisor
**Kind:** additive
**Status:** approved (initiative chart fallback)

## Change

Add the file `~/Library/Application Support/ccl/hub-health.json`. The `hub` component owns it. Schema version 1.

| Field | Type | Nullable | Default | Constraints |
|-------|------|----------|---------|------------|
| schemaVersion | integer | no | 1 | Must equal 1. |
| state | string | no | `ok` | `ok` or `unhealthy`. |
| detail | string | no | `""` | `hub unhealthy` when the state reads `unhealthy`. |
| updatedAt | string | no | set by each write | RFC 3339 UTC. |
| starts | array of string | no | `[]` | RFC 3339 UTC times of recent starts, oldest first. |

## Approval

The chart row for step 11 lists no schema change. The `**Unpredicted additive changes:**` field of `initiative.md` reads `pre-approved`. The change adds one file and removes nothing, so it is additive. No existing name or type changes.

## Rollback

Delete the file. The next `ccl hub ensure` treats a missing file as an empty history.
