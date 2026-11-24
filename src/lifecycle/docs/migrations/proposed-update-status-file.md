# Migration proposal: update status file and the hub field

**Component:** lifecycle
**Feature:** 0000018-update-restart
**Kind:** additive
**Status:** approved (initiative chart)

## Change

1. Create the file `update.json` at schema version 1. It holds `schemaVersion`, `id`, `kind`, `state`, `outcome`, `cask`, `versionBefore`, `versionAfter`, `startedAt`, `finishedAt`, and `detail`. See `src/lifecycle/docs/data-contract.md` for every field.
2. Add the optional boolean field `hub` to each session in `job.json`. The writer omits it when false. A file without it reads as before, so the schema version of `job.json` stays 1.

## Approval

Row 9 of `## Schema changes` in `plan/_archive/0000001-initial-build-initiative-2026-11-24/initiative.md` lists change 1: step 9, component `lifecycle`, "New update status file", kind `additive`. The human's confirmation of the chart approved it.

Change 2 matches no row. The chart sets `**Unpredicted additive changes:**` to `pre-approved`, so the agent applies the fallback. The change adds a field and removes nothing.

The agent logged `Schema change approved (initiative chart): src/lifecycle/docs/migrations/proposed-update-status-file.md` in the build log.

## Destructive operations

None. The change adds a file and a field and removes nothing.
