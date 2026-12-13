---
title: "Retrospective: 2026-12-10 - Project rows show the git branch"
summary: "A blameless review of run 0000119, and the change it files."
status: "open"
---
# Retrospective: 2026-12-10 - Project rows show the git branch

**Mode:** run
**Subject:** 0000119-project-rows-show-the-git-branch
**Date:** 2026-12-10

## Summary

Each project row now shows its git branch, in the TUI and in `ccl project list`. PR #92 passed CI with no rework. One merge conflict stopped the run.

## What helped

- The chart rows fixed the `git` command, the refresh time, and the row layout, so P0 had no open fork (`build-log.md`, P0 `Decision applied` lines).
- The review cycle found that the branch width measure differed from the box drawing, and added a test (`build-log.md`, `Improve: REQ-002`).

## What slowed the work

- The PR conflicted with the initiative branch on header lines after step 5 merged (`plan/postmortems/2026-12-10-stamp-line-merge-stop-in-step-1.md`).
- The longest CI run took 410 seconds against a limit of 420. Its `gates` job ran for under 2 minutes and started 5 minutes after the run began (run 48555570080).
- The P3 block went into the build log late, because `gate-write` blocked the command that held it (`build-log.md`, P3 note).

## Keep

- Settle the command, timing, and layout of a TUI change in chart rows (`plan/current-initiative/initiative.md`, `## Decisions`).

## Change

- Resolve header lines of living docs and component manifests with no stop (`ravintio-zero/scripts/shared-files.mjs`).

## Actions

| Change | Owner | Lives in | Verified by | Filed as |
|--------|-------|----------|-------------|----------|
| Resolve header lines in `shared-files.mjs` | pack maintainers | `ravintio-zero/scripts/shared-files.mjs` | a pack test | backlog 0000872 in `ravintio/zero`, uncommitted, names run 0000119 |
