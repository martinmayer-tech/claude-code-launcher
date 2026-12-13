---
title: "Retrospective: 2026-12-10 - Coverage gate refuses a terminal"
summary: "A blameless review of run 0000123, and the change it files."
status: "open"
---
# Retrospective: 2026-12-10 - Coverage gate refuses a terminal

**Mode:** run
**Subject:** 0000123-coverage-gate-refuses-a-terminal
**Date:** 2026-12-10

## Summary

The coverage gate now exits 2 on a terminal, and PR #90 passed CI on its first push. The run had no rework and no stop.

## What helped

- The chart row named the terminal check and the exit code, so P0 had no open fork (`plan/current-initiative/initiative.md`, `## Decisions`).
- The macOS `script` command gave the test a terminal with no new module (`src/cli/coverage_terminal_test.go`).

## What slowed the work

- The ship check failed on the documentation unit, which had no `RED:` line (`build-log.md`, P2 note).
- The strict-mode hook fired again when a subagent reported back (`build-log.md`, P3, strict mode line).

## Keep

- Name the detection method in the chart row for a script change (`plan/_archive/0000123-coverage-gate-refuses-a-terminal-2026-12-10/design.md`).

## Change

- Say which failing check a documentation unit runs, or exempt it from the log check (`ravintio-zero/scripts/build-log-check.mjs`, check 7).

## Actions

| Change | Owner | Lives in | Verified by | Filed as |
|--------|-------|----------|-------------|----------|
| A failing check or an exemption for documentation units | pack maintainers | `ravintio-implement` skill or `build-log-check.mjs` | a pack test | backlog 0000871 in `ravintio/zero`, uncommitted, names run 0000123 |
