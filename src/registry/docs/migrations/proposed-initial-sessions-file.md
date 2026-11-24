# Migration proposal: initial sessions.json schema

**Component:** registry
**Feature:** 0000006-session-registry
**Kind:** additive
**Status:** approved (initiative chart)

## Change

Create the file `sessions.json` at schema version 1. It holds `schemaVersion` and a `sessions` array of entries. See `src/registry/docs/data-contract.md` for every field.

## Approval

Row 3 of `## Schema changes` in `plan/_archive/0000001-initial-build-initiative-2026-11-24/initiative.md` lists this change: step 3, component `registry`, "New `sessions.json` with a schema version", kind `additive`. The human's confirmation of the chart approved it.

The agent logged `Schema change approved (initiative chart): src/registry/docs/migrations/proposed-initial-sessions-file.md` in the build log.

## Destructive operations

None. The change adds a file and removes nothing.
