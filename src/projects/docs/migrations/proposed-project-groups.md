# Migration proposal: project group files

**Component:** projects
**Step:** 4 of initiative 0000114
**Kind:** additive
**Status:** approved (initiative chart)

## Change

Add a `groups/` folder in the `ccl` settings folder, beside `projects/`. A missing folder means no groups.

| File | Type |
|------|------|
| `groups/{group}` | text, one project name per line |

## Approval

The `## Schema changes` table of `plan/current-initiative/initiative.md` lists row 4: component `projects`, this folder and file form, Kind `additive`. This proposal matches that row.

## Rollback

Delete the `groups/` folder. No project changes.
