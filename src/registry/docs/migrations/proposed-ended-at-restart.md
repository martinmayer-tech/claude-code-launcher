# Migration proposal: ended at restart

**Component:** registry
**Step:** 3 of initiative 0000114
**Kind:** additive
**Status:** approved (initiative chart)

## Change

Add the boolean field `endedAtRestart` to each entry in `sessions.json`. A missing field reads as false. The schema version stays 1.

## Approval

The `## Schema changes` table of `initiative.md` lists row 3. The row names component `registry` and Kind `additive`. It also names this field. This proposal matches it on step, component, field, and type.

## Rollback

An older `ccl` ignores the field and drops it on its next write.
