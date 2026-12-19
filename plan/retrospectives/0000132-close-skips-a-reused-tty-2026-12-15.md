---
title: "Retrospective: 2026-12-15 - Close skips a reused tty"
summary: "A blameless review of run 0000132, and the change it files."
status: "open"
---
# Retrospective: 2026-12-15 - Close skips a reused tty

**Mode:** run
**Subject:** 0000132-close-skips-a-reused-tty
**Date:** 2026-12-15

## Summary

`ccl close` no longer closes a shell window that reuses the tty of an exited row. PR #103 passed CI on its first push. The run had no rework and no stop.

## What helped

- The chart row named the exact fix, so P0 had no open fork (`plan/_archive/0000129-ccl-sessions-stay-accurate-initiative-2026-12-19/initiative.md`, `## Decisions`).
- The terminal fake and the temporary registry let the tests model a reused tty with no real window (`src/sessions/close_test.go:501`).
- A check of the callers of `findWindow` found that `PruneLaunchers` shares it, before the code changed (`src/sessions/prune.go:29`).

## What slowed the work

- The build-log prose check failed three times on `Decision` lines that it read as one long sentence (`build-log.md`, P0 block).
- `build-log-check.mjs` failed the docs unit for want of `RED:` and `GREEN:` lines (`build-log.md`, P4 block).

## Keep

- Read every caller of a shared function when the chart row names only one caller (`req-001-exited-row-skips-the-tty-lookup.md`, fourth functional requirement).

## Change

- Give a docs-only unit a class that the log check and the metrics script accept. Let the prose check treat each `Decision` line as its own sentence (`ravintio-zero/scripts/build-log-check.mjs`, `ravintio-zero/scripts/prose-check.mjs`).

## Actions

| Change | Owner | Lives in | Verified by | Filed as |
|--------|-------|----------|-------------|----------|
| A docs-only unit class and a `Decision` line rule | pack maintainers | `ravintio-zero/scripts/` and the dispatch standards | a pack test | backlog 0000914 in `ravintio/zero`, uncommitted, names run 0000132 |
