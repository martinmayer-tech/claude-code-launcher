# Migration proposal: initial repo config

**Component:** repos
**Step:** 4 of initiative 0000001
**Kind:** additive
**Status:** approved (initiative chart)

## Change

Add the repo config file `~/.ccl/repos.json` with schema version 1.

| Field | Type |
|-------|------|
| `schemaVersion` | integer |
| `roots` | array of string |
| `aliases` | object, name to path |

## Approval

The `## Schema changes` table of `plan/_archive/0000001-initial-build-initiative-2026-11-24/initiative.md` lists row 4: component `repos`, "New repo config with roots and aliases", Kind `additive`. This proposal matches that row on step, component, and fields. The human approved the row when they confirmed the chart.

## Rollback

Delete `~/.ccl/repos.json`. The component then falls back to the default root.
