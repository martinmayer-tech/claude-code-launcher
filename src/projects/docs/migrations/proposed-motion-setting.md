# Migration proposal: motion setting file

**Component:** projects
**Step:** 7 of initiative 0000041
**Kind:** additive
**Status:** approved (initiative chart)

## Change

Add one optional `motion` file in the `ccl` data folder, beside the `projects/` folder. A missing file means on.

| File | Type |
|------|------|
| `motion` | text, one line, `on` or `off` |

## Approval

The `## Schema changes` table of `plan/_archive/0000041-projects-and-tui-initiative-2026-11-28/initiative.md` lists row 7: component `projects`, "New `motion` setting file, outside any project folder", Kind `additive`. This proposal matches that row on step, component, and file. The human approved the row when they confirmed the chart.

## Rollback

Delete the `motion` file. Motion then reads as on.
