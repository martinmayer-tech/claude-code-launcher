---
title: "Retrospective: 2026-12-15 - Resumed sessions show once"
summary: "A blameless review of run 0000130, and the gap it records."
status: "open"
---
# Retrospective: 2026-12-15 - Resumed sessions show once

**Mode:** run
**Subject:** 0000130-resumed-sessions-show-once
**Date:** 2026-12-15

## Summary

`External` and `Reconcile` now match a session file to a ccl row by process. PR #104 passed CI on its first push. The run had no stop.

## What helped

- The chart row named the match rule and the id rule, so P0 had no open fork (`plan/_archive/0000129-ccl-sessions-stay-accurate-initiative-2026-12-19/initiative.md`, `## Decisions`).
- Fake sources for the file list and the prober let the tests cover the match with no live process (plan/_archive/0000130-resumed-sessions-show-once-2026-12-15/verification-report.md).

## What slowed the work

- Two `cli` tests read the real `~/.claude/sessions` folder through the default source. One failed on this machine (plan/_archive/0000130-resumed-sessions-show-once-2026-12-15/build-log.md, P2 deviation line).
- The gate hook checks the path of a command before the command runs. An edit to `design.md` in the same command did not count (plan/_archive/0000130-resumed-sessions-show-once-2026-12-15/build-log.md, P2).

## Keep

- Close each default source in a test that opens a registry, with `WithExternalSource(nil)` and `WithPIDProber(nil)` (`src/registry/registry_test.go`, `newReg`).

## Change

- Give the `cli` tests one helper that opens a registry with every default source closed (`src/cli/`, a later step).

## Actions

| Change | Owner | Lives in | Verified by | Filed as |
|--------|-------|----------|-------------|----------|
| A shared `cli` test helper with closed sources | ccl maintainers | `src/cli/` tests | `go test ./src/cli/` on a machine with a live session | none: the two failing tests now close their sources |
