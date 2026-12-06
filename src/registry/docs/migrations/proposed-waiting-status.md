# Migration proposal: waiting status

**Component:** registry
**Step:** 3 of initiative 0000063
**Kind:** additive
**Status:** approved (initiative chart)

## Change

Add the value `waiting` to the `status` field of each `sessions.json` entry. The field stays a string. The schema version stays 1.

| Field | Type |
|-------|------|
| `status` | string, now one of `running`, `waiting`, `window-lost`, `exited`, `unknown` |

## Approval

The `## Schema changes` table of `plan/_archive/0000063-cli-help-and-tui-v2-initiative-2026-11-29/initiative.md` lists row 3. The row names component `registry`, Kind `additive`, and the change "Add a `waiting` value to the session status in `sessions.json`". Claude Code 2.1.332 reports a waiting state in its session files, so the condition holds. This proposal matches the row on step, component, and field. The human approved the row when they confirmed the chart.

## Rollback

A reader of the old schema treats an unknown status as unknown. Reconcile rewrites the value on its next run.
