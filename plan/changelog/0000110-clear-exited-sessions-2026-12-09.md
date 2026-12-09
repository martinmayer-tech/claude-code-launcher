# Changelog (0000110-clear-exited-sessions, 09 Dec 2026)

**Feature:** Clear exited sessions
**Version:** set by the merge queue at merge
**PR:** pending

## What changed

- `ccl list --prune` removes every exited session and prints `pruned {name}` for each. With `--json`, the object adds a `pruned` list.
- `ccl list` and the first load of the TUI drop each exited session that is more than 7 days old. A refresh tick drops nothing.
- `x` in the sessions pane removes the selected exited session after a second `x`. On any other status the status line says so and nothing changes.
- The `sessions` component gains `PruneExited`. The `Backend` interface gains `DropOld` and `Forget`, and the `cli` backend implements both.

## Why

On 2026-12-09, `ccl list` showed 18 entries and every one read `exited`. No command removed an exited entry, so the list filled with sessions that ended long ago.

## Deviations

None.

## Validation results

- The suite with the race detector, lint, vulnerability check, coverage gate (92.3%), and file gates pass.
- The built `ccl` binary dropped the old exited entry, pruned the rest on `--prune`, and exited 2 on an unknown flag.
- The `x` key on a real screen is not-verifiable in an unattended run.

## Skipped phases

None.
