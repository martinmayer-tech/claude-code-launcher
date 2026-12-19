---
title: "Retrospective: 2026-12-19 - Restart mark survives a failed check"
summary: "A blameless review of run 0000131, and the change it files."
status: "open"
---
# Retrospective: 2026-12-19 - Restart mark survives a failed check

**Mode:** run
**Subject:** 0000131-restart-mark-survives-a-failed-check
**Date:** 2026-12-19

## Summary

A failed first check after a boot no longer costs a session its restart mark. PR #106 passed CI on its first push. The run had no rework and no stop.

## What helped

- The chart row named the exact fix, so P0 had no open fork (`plan/_archive/0000129-ccl-sessions-stay-accurate-initiative-2026-12-19/initiative.md`, `## Decisions`).
- The fake listers and the fake boot time let the tests model a failed first check with no real reboot (`src/registry/restart_test.go:222`).
- A read of the stored states before the change showed that an old exited row would gain the mark. The step added a guard before the first test ran (`design.md`, `## Risks`).

## What slowed the work

- The build-log prose check and `build-log-check.mjs` disagreed on one `Decision` line. The check wants the full fork text, and the prose check limits a sentence to 25 words (`build-log.md`, P0 block).
- `gate-write` blocked the first batch of P0 files, because the sentinel did not exist when the command started (`ravintio-zero/standards/hook-enforcement.md`).

## Keep

- Trace each stored state through the reconcile before the code changes, when a chart row names only one transition (`design.md`, `## Risks`).

## Change

- Let the prose check treat a `Decision` line as one list item, so a long fork text passes both checks (`ravintio-zero/scripts/prose-check.mjs`, `ravintio-zero/scripts/build-log-check.mjs`).

## Actions

| Change | Owner | Lives in | Verified by | Filed as |
|--------|-------|----------|-------------|----------|
| A `Decision` line rule for the prose check | pack maintainers | `ravintio-zero/scripts/` | a pack test | backlog 0000914 in `ravintio/zero`, filed by run 0000132 |
