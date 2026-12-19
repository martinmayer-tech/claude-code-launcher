---
title: "Backlog Entry: 0000135 - The cli tests rewrite the real session list"
summary: "Three restore tests open the real ccl registry, so go test changes the rows in the user's sessions.json."
status: "open"
priority: "high"
theme: "tests"
---
# Backlog Entry: 0000135 - The cli tests rewrite the real session list

**Source feature:** none (human request)

**Source phase:** none (human request)

**Deferral source:** human request

**Date filed:** 2026-12-19

---

## Problem

`go test ./src/cli` opens the registry in `~/Library/Application Support/ccl` and reconciles it. The tests then write their verdicts to the real `sessions.json`. Three tests do this:

- `TestReq003RestoreReopensEachSessionOnce` in `src/cli/restore_test.go`
- `TestReq003RestoreWithNoJobExits0` in `src/cli/restore_test.go`
- `TestReq004BackendRestoreWithNoJob` in `src/cli/tui_test.go`

Each one calls `newJobEnv`, which replaces `newJob` only. The restore command then finds no waiting job and opens the default registry. `newReopenEnv` in `src/cli/restart_reopen_test.go` replaces `newLister` and sets a temporary `HOME`, so its tests don't have this fault.

**Evidence from 2026-12-19:** a check ran the tests with `HOME` set to a throwaway folder. That folder held a copy of one real row and the session file of its live process. The row started as `running`.

1. The tests at `81de4ea`, which hold feature 0000130, changed the row to the resumed session id. It still read `running`.
2. The tests at `01bb946`, which lack feature 0000130, then changed the row to `exited`. The process was still running.

The same two test runs had happened against the real folder that morning. The real row `claude-code-launcher-4` holds the same wrong values, with an `updatedAt` of 11:49:16. A test run from any older branch can do this again.

`ccl restore` also reopens rows that carry `endedAtRestart`. A test run might therefore open real sessions after a reboot. Nobody has tested that case.

## Suggested Action

Make `newJobEnv` replace `newLister` and set a temporary `HOME`. Add one check that fails when any test in `src/cli` writes to the real data folder. For example, `TestMain` can set `HOME` to a temporary folder for the whole package.

## Why Deferred

The human asked for a backlog entry. No run was active, and a code change needs a confirmed design.
