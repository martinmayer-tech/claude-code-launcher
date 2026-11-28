# Migration proposal: remove the hub component and its data contract

**Component:** hub
**Step:** 5 of initiative 0000041
**Kind:** destructive
**Status:** approved (human, 2026-11-28)

## Change

Remove the `hub` component. Its data contract describes one file, `~/Library/Application Support/ccl/hub-health.json`, with schema version 1. The file loses its owner. `ccl install` and `ccl uninstall` delete it. They also delete the hub folder, `logs/hub-supervisor.log`, and the launch agent plist `com.ccl.hub-supervisor.plist`.

| Removed | Path |
|---------|------|
| Data contract | `src/hub/docs/data-contract.md` |
| File | `{data}/hub-health.json` |
| Hub folder | `{data}/hub/` |
| Log | `{data}/logs/hub-supervisor.log` |
| Plist | `~/Library/LaunchAgents/com.ccl.hub-supervisor.plist` |

## Approval

The `## Schema changes` table of `plan/current-initiative/initiative.md` lists row 5: component `hub`, "Remove the component and its data contract for the hub folder and `hub-health.json`", Kind `destructive`. Hard Limit 4 allows no pre-approval. The step stops until the human approves.

## Rollback

The data is a health record that the supervisor rewrites on each run. Nothing reads it after the removal, so a rollback restores the code from the previous release and the supervisor writes the file again.
