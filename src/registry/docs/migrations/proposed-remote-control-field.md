# Migration proposal: remoteControl field

**Component:** registry
**Step:** 2 of initiative 0000041
**Kind:** additive
**Status:** approved (initiative chart)

## Change

Add a `remoteControl` boolean to each `sessions.json` entry. A missing field reads as false. The schema version stays 1.

| Field | Type |
|-------|------|
| `remoteControl` | boolean |

## Approval

The `## Schema changes` table of `plan/_archive/0000041-projects-and-tui-initiative-2026-11-28/initiative.md` lists row 2: component `registry`, "New `remoteControl` field in each `sessions.json` entry", Kind `additive`. This proposal matches that row on step, component, and field. The human approved the row when they confirmed the chart.

## Rollback

Ignore the field. A reader of the old schema skips an unknown key.
