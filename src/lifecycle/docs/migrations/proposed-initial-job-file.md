# Migration proposal: initial job.json schema

**Component:** lifecycle
**Feature:** 0000016-snapshot-restore
**Kind:** additive
**Status:** approved (initiative chart)

## Change

Create the file `job.json` at schema version 1, and the lock file `job.lock`. `job.json` holds `schemaVersion`, `phase`, `startedAt`, `updatedAt`, and a `sessions` array. See `src/lifecycle/docs/data-contract.md` for every field.

## Approval

Row 8 of `## Schema changes` in `plan/_archive/0000001-initial-build-initiative-2026-11-24/initiative.md` lists this change: step 8, component `lifecycle`, "New job state file", kind `additive`. The human's confirmation of the chart approved it.

The agent logged `Schema change approved (initiative chart): src/lifecycle/docs/migrations/proposed-initial-job-file.md` in the build log.

## Destructive operations

None. The change adds files and removes nothing.
