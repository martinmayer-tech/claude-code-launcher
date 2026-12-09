# Migration proposal: notify setting file

**Component:** projects
**Step:** 2 of initiative 0000102
**Kind:** additive
**Status:** approved (initiative chart)

## Change

Add one optional `notify` file in the `ccl` data folder, beside the `motion` file. A missing file means on.

| File | Type |
|------|------|
| `notify` | text, one line, `on` or `off` |

## Approval

The `## Schema changes` table of `plan/_archive/0000102-ccl-sessions-at-a-glance-initiative-2026-12-09/initiative.md` lists row 2: component `projects`, a `notify` file in the ccl settings folder next to the `motion` file, Kind `additive`. This proposal matches that row on step, component, and file. The human approved the row when they confirmed the chart.

## Rollback

Delete the `notify` file. Notifications then read as on.
