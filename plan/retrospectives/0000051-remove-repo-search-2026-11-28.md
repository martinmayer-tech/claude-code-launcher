---
title: "Retrospective: 2026-11-28 - Remove repos.json and the root search"
summary: "A blameless review of step 3 of initiative 0000041, which removed the repos component."
status: "closed"
---
# Retrospective: 2026-11-28 - Remove repos.json and the root search

> Path: `plan/retrospectives/0000051-remove-repo-search-2026-11-28.md`. Written by `ravintio-retrospective`.

**Mode:** run
**Subject:** 0000051-remove-repo-search
**Date:** 2026-11-28

## Summary

Step 3 removed `ccl repos`, the `repos` component, and every read of `~/.ccl/`. Two units reached Done with no RED line, and the run needed late RED lines before it could ship.

## What helped

- The chart named the destructive stop in advance, so the wait had a known cause (`plan/postmortems/2026-11-28-destructive-schema-stop-in-step-3.md`).
- A guard test fails on any shipped file that names `.ccl` (`src/cli/ccl_folder_guard_test.go`).
- `build-log-check.mjs` found the missing RED lines before the PR (build log, P3 block).

## What slowed the work

- The approval wait took about 32 hours of the 1958 P2 minutes (build log, P2 block).
- The RED gap surfaced only at P3, so ship needed rework and a second stop (`plan/postmortems/2026-11-28-unit-done-without-red-in-step-3.md`).
- The write gate blocked the `design.md` edit until the path form changed (build log, P2 `Departure:` line on `./product.yml`).

## Keep

- Chart-time approval for each destructive change, with the stop named in the chart (`plan/_archive/0000041-projects-and-tui-initiative-2026-11-28/initiative.md`, stop conditions).

## Change

- Run the rule 7 check for one unit when it logs `Done:`, so a missing RED stops P2 and not ship (`plan/backlog/0000059-red-check-at-unit-done/entry.md`).

## Actions

| Change | Owner | Lives in | Verified by | Filed as |
|--------|-------|----------|-------------|----------|
| Check RED and GREEN at each unit Done line | pack maintainer | `ravintio-zero/scripts/build-log-check.mjs` | A test that logs `Done:` with no RED and expects a stop | 0000059, which names this retrospective |
