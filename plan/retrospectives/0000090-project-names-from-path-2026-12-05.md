---
title: "Retrospective: 2026-12-05 - Project names from the path"
summary: "A blameless review of step 1 of initiative 0000089, and the changes it files."
status: "open"
---
# Retrospective: 2026-12-05 - Project names from the path

> Path: `plan/retrospectives/0000090-project-names-from-path-2026-12-05.md`. Written by `ravintio-retrospective`.

**Mode:** run
**Subject:** 0000090-project-names-from-path
**Date:** 2026-12-05

## Summary

The step added the projects folder setting and the default name from the path. It ran with no stop and no validation self-correction, and CI passed on the first push.

## What helped

- The chart's decision rows fixed the command name, the default, and the name rule, so P0 needed no question (`build-log.md`, the `Decision applied` lines).
- One-file units ran inline with a failing test first (`build-log.md`, the `RED:` lines under P2).
- A run of the built binary with a temporary `HOME` checked the CLI and the TUI prompt (`verification-report.md`).

## What slowed the work

- The first start command wrote the sentinel and other plan files together, and `gate-write` blocked it. The build log holds no line for this block.
- The prose check at commit time rejected plan files in P0 and P3. The build log holds no line for these rejections.
- A strict-mode stop appeared after a background task ended in P0. Commit `50d5f12` holds the session id that cleared it.
- Review of `src` before the archive found that the new migration proposal named the active chart path. Step 4 of this initiative expects no such new match (commit `d96d27a`).

## Keep

- Chart decision rows that name the command and the rule (`build-log.md`).

## Change

- Fix the manifests that point at `plan/current` (`src/resume/component.yml`, `src/terminal/component.yml`).
- Keep a step session clear of the strict-mode stop after a task notification.

## Actions

| Change | Owner | Lives in | Verified by | Filed as |
|--------|-------|----------|-------------|----------|
| Point two manifests at real folders | repo maintainers | `src/resume/`, `src/terminal/` | No manifest names `plan/current` | `plan/backlog/0000094-manifests-point-at-plan-current/entry.md` |
| Fix the strict-mode stop in step sessions | pack maintainers | the pack repo | A notification test passes | Entry `0000755-step-session-strict-ack` in the pack repo, uncommitted |
