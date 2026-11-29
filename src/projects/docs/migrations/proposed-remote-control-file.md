# Migration proposal: remote-control file

**Component:** projects
**Step:** 2 of initiative 0000041
**Kind:** additive
**Status:** approved (initiative chart)

## Change

Add an optional `remote-control` file to each project folder. A missing file means off.

| File | Type |
|------|------|
| `remote-control` | text, one line, `on` or `off` |

## Approval

The `## Schema changes` table of `plan/_archive/0000041-projects-and-tui-initiative-2026-11-28/initiative.md` lists row 2: component `projects`, "New `remote-control` file in each project folder. A missing file means off.", Kind `additive`. This proposal matches that row on step, component, and file. The human approved the row when they confirmed the chart.

## Rollback

Delete the `remote-control` files. Every project then reads as off.
