# Migration proposal: remove the hub field

**Component:** registry
**Step:** 5 of initiative 0000041
**Kind:** destructive
**Status:** approved (human, 2026-11-28)

## Change

Remove the `hub` boolean from each `sessions.json` entry. A reader ignores an old `hub` key, and the next write drops it. The schema version stays 1. An old entry with `"hub": true` becomes an ordinary session.

| Field | Type |
|-------|------|
| `hub` | boolean (removed) |

## Approval

The `## Schema changes` table of `plan/_archive/0000041-projects-and-tui-initiative-2026-11-28/initiative.md` lists row 5: component `registry`, "Remove the `hub` field from `sessions.json` entries", Kind `destructive`. Hard Limit 4 allows no pre-approval. The step stops until the human approves.

## Rollback

Add the field back with default `false`. No data in the field matters after the hub is gone.
