# Migration proposal: projects folder file

**Component:** projects
**Step:** 1 of initiative 0000089
**Kind:** additive
**Status:** approved (initiative chart)

## Change

Add one optional `root` file in the `ccl` data folder, beside the `motion` file. A missing file means `~/d`.

| File | Type |
|------|------|
| `root` | text, one line, an absolute folder path |

## Approval

The `## Schema changes` table of `plan/current-initiative/initiative.md` lists row 1. The row names component `projects` and a `root` file next to the `motion` file, with Kind `additive`. This proposal matches that row on step, component, and file. The human approved the row when they confirmed the chart.

## Rollback

Delete the `root` file. The projects folder then reads as `~/d`.
