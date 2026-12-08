# Migration proposal: projects folder setting file

**Component:** projects
**Step:** 1 of initiative 0000089
**Kind:** additive
**Status:** approved (initiative chart)

## Change

Add one optional `root` file in the `ccl` data folder, beside the `motion` file. It holds the projects folder path. A missing file means `~/d`.

| File | Type |
|------|------|
| `root` | text, one line, an absolute folder path |

## Approval

Row 1 of the `## Schema changes` table in `plan/_archive/0000089-ccl-backlog-sweep-initiative-2026-12-06/initiative.md` covers this change. The row names component `projects` and Kind `additive`. It describes a `root` file next to the `motion` file. This proposal matches the row on step, component, and file.

## Rollback

Delete the `root` file. The projects folder then reads as `~/d`.
