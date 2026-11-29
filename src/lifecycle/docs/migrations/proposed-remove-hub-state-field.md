# Migration proposal: remove the hub field from job.json sessions

**Component:** lifecycle
**Step:** 5 of initiative 0000041
**Kind:** destructive
**Status:** approved (human, 2026-11-28)

## Change

Remove the optional `hub` boolean from each session in `job.json`. Remove the `IncludeHub` setting from the snapshot call, which never reached disk. A reader ignores an old `hub` key. The schema version stays 1. A reopen after the change runs one pass, with no hub last.

| Field | Type |
|-------|------|
| `sessions[].hub` | boolean (removed) |

## Approval

The `## Schema changes` table of `plan/_archive/0000041-projects-and-tui-initiative-2026-11-28/initiative.md` has no row for `lifecycle` in step 5. Discovery found the field. Removing a field is destructive, so Hard Limit 4 applies. The step stops until the human approves.

## Rollback

Add the field back as optional. A job file lives only while an update or restart runs, so no stored data depends on it.
