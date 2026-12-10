# Changelog (0000119-project-rows-show-the-git-branch, 2026-12-10)

**Feature:** Project rows show the git branch
**Version:** set by the merge queue at merge
**PR:** pending

## What changed

- Each project row in the TUI shows the git branch of its folder, with `*` when tracked files have changes. The branch refreshes every 10 seconds.
- `ccl project list` adds a `BRANCH` column under a new header line. `--json` adds `branch` and `dirty`.
- A folder with no repository, a failed `git`, or a read past 2 seconds shows no branch.
- The `Backend` interface gains `GitStates`, and the `tui` package exports `GitState` and `GitInterval`.

## Why

To learn which branch a project sat on, the human had to open a shell and run `git status` in the folder.

## Deviations

- `git` also gets `--no-optional-locks` and `-c core.fsmonitor=false`, and loses `GIT_DIR`, `GIT_WORK_TREE`, and `GIT_INDEX_FILE`. A poll then takes no lock and starts no monitor (ADR-0000042).

## Validation results

Pending.

## Skipped phases

None.
