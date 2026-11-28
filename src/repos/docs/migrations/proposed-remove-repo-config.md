# Migration proposal: remove the repo config

**Component:** repos
**Step:** 3 of initiative 0000041
**Kind:** destructive
**Status:** approved (human, 2026-11-28)

## Change

Remove the `repos` component and its data contract for `~/.ccl/repos.json`. No code reads or writes the file after this step.

| Item | Change |
|------|--------|
| `src/repos/` | Deleted with its manifest, docs, and tests |
| `~/.ccl/repos.json` | Left on disk. No code reads or reports it. The human dropped the `ccl doctor` warning on 2026-11-28. |
| `roots` and `aliases` fields | No owner. Schema version 1 retires. |
| `CCL_ROOTS` | No code reads it |
| `product.yml`, `docs/` | No longer list `repos` |

The step deletes no user data. It deletes the component that owned the file.

## Approval

The `## Schema changes` table of `plan/current-initiative/initiative.md` lists row 3: component `repos`, "Remove the component and its data contract for `~/.ccl/repos.json`", Kind `destructive`. Hard Limit 4 allows no pre-approval. A human approves this proposal before the agent deletes `src/repos/`.

## Rollback

Restore `src/repos/` and the `product.yml` entry from the commit before the removal. The old file needs no restore, because the step never touches it.
