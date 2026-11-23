---
title: "Retrospective: 2026-11-23 - Scaffold and quality gates"
summary: "A blameless review of the scaffold run and the changes it files."
status: "open"
---
# Retrospective: 2026-11-23 - Scaffold and quality gates

**Mode:** run
**Subject:** 0000002-scaffold-and-gates
**Date:** 2026-11-23

## Summary

The run shipped the Go scaffold and the CI gates with no blocked stop and no rework loop. P3 took the longest because the pack suite did not finish.

## What helped

- The chart decisions settled the coverage gate and the Go version before P2 (`build-log.md` P0 block).
- The local gates matched the CI gates, so the first CI run passed (`gh pr checks 2`).

## What slowed the work

- The pack suite `ravintio-zero/tests/run-tests.sh` ran longer than 500 seconds and left stray processes (`build-log.md` P3 block).
- The P3 block has a 146 minute wall clock because the session paused between P2 and P3. The block does not separate idle time.

## Keep

- Run the Go gates locally before the PR (`build-log.md` P2 block).

## Change

- Give the pack suite a time budget or a changed-files mode, so P3 can finish in a developer repo (`build-log.md` P3 block).

## Actions

| Change | Owner | Lives in | Verified by | Filed as |
|--------|-------|----------|-------------|----------|
| Add a time budget or a changed-files mode to the pack suite | Pack maintainers | `ravintio-zero/tests/run-tests.sh` | A P3 run that finishes in under 10 minutes | Not filed. The step reports it in the PR. |
