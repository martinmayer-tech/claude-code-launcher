---
title: "Retrospective: 2026-11-30 - Project actions and two panes in the TUI"
summary: "A blameless review of step 2 of initiative 0000076, and the two changes it files."
status: "open"
---
# Retrospective: 2026-11-30 - Project actions and two panes in the TUI

> Path: `plan/retrospectives/0000078-tui-project-actions-2026-11-30.md`. Written by `ravintio-retrospective`.

**Mode:** run
**Subject:** 0000078-tui-project-actions
**Date:** 2026-11-30

## Summary

The step added two panes, six project keys, a filter, a help view, mouse support, and `ccl project rename`. The run took 21 minutes with 0 self-corrections and green CI on the first push.

## What helped

- The chart's `## Decisions` rows named the layout, keys, rename, filter, mouse, and image rules, so P0 asked no question (`build-log.md` in the archive, lines `Decision applied`).
- A pseudo-terminal run that sent real keys and mouse sequences confirmed the store state after each action (`verification-report.md` in the archive).
- The existing `captureStates` helper made the eight images a matter of new states and not new tooling (`src/tui/capture_test.go`).

## What slowed the work

- The `textinput` package imports a module that `go.sum` lacks, which the chart did not list. The step wrote its own text field (`build-log.md`, the `Detail` line under `GREEN: U-tui`).
- The gate-write hook blocked a command that wrote the sentinel and the build log together, and `git add` with a variable hit the forced-add guard. Each cost one retry.
- `prose-check` rejected three commits for long sentences and one passive in plan files (commits `ba987f8`, `4f74c39`, `11a32e4`).

## Keep

- Chart rows that pre-approve layout, keys, and image rules (`## Decisions` in `plan/_archive/0000076-tui-projects-and-colour-initiative-2026-11-30/initiative.md`).
- A pseudo-terminal check of keys and mouse beside the model tests (`verification-report.md`).

## Change

- Check the imports of each listed package at Chart, so an unlisted module shows before the step starts (`go.sum` error in P2).
- Write the sentinel before any other plan file at P0 start (`orchestrator-p0-start-actions.md`, steps 4 and 5).

## Actions

| Change | Owner | Lives in | Verified by | Filed as |
|--------|-------|----------|-------------|----------|
| Check the modules that a listed package imports | pack maintainers | `ravintio-zero/standards/roadmap-standards.md` | A chart review lists each missing module | `plan/backlog/0000082-chart-checks-transitive-modules/entry.md` |
| Write the sentinel first at P0 start | pack maintainers | `.claude/skills/ravintio-orchestrator/references/orchestrator-p0-start-actions.md` | A P0 start with no blocked write | `plan/backlog/0000083-sentinel-order-in-p0-start/entry.md` |
