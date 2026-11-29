# Migration proposal: initial project folders

**Component:** projects
**Step:** 1 of initiative 0000041
**Kind:** additive
**Status:** approved (initiative chart)

## Change

Add the data store `~/Library/Application Support/ccl/projects/{name}/`, one folder for each project, with a `path` file.

| File | Type |
|------|------|
| `path` | text, one line |

## Approval

The `## Schema changes` table of `plan/_archive/0000041-projects-and-tui-initiative-2026-11-28/initiative.md` lists row 1: component `projects`, "New data store ... with a `path` file", Kind `additive`. This proposal matches that row on step, component, and files. The human approved the row when they confirmed the chart.

## Rollback

Delete `~/Library/Application Support/ccl/projects/`. `ccl project list` then shows no projects.
