---
title: "Retrospective: 2026-11-25 - Terminal adapter works on real Terminal"
summary: "A blameless review of step 1 of initiative 0000031, and the change it files."
status: "open"
---
# Retrospective: 2026-11-25 - Terminal adapter works on real Terminal

**Mode:** run
**Subject:** 0000032-terminal-adapter-real-terminal
**Date:** 2026-11-25

## Summary

The step fixed the tab separator, the list speed, the launcher cleanup, and the doctor fixes. The real-Terminal run also found a close fault, which the step fixed and recorded as REQ-006.

## What helped

- The Automation grant was present, so the `CCL_E2E=1` suite ran in the session and found the close fault that CI could not (`plan/_archive/0000032-terminal-adapter-real-terminal-2026-11-25/build-log.md`, P2 block).
- Chart baselines and decision rows named the 29-second target and the grant fork, so the step needed no stop (`plan/_archive/0000031-terminal-fixes-initiative-2026-11-26/initiative.md`).

## What slowed the work

- The P0 baseline ran the pack suite, which takes about 2 hours and which CI does not run (`baseline-failures.md` in the archive).
- Early close attempts left five windows with an unanswered confirm sheet. No check listed leftover windows after a failed test run (`verification-report.md` in the archive).
- The step logged the P3 block after the checks ran, so its Start time did not match the work (build log, P3 block).

## Keep

- Run the real-Terminal suite in the step when the grant exists, and diff the window list before and after (`verification-report.md`).

## Change

- Name a fast baseline command for this repo so P0 and P2 stop running the pack suite (`plan/backlog/0000034-fast-baseline-command/entry.md`).

## Actions

| Change | Owner | Lives in | Verified by | Filed as |
|--------|-------|----------|-------------|----------|
| Fast baseline and full-suite command | The pack maintainers | `product.yml` or a repo instruction | A step P0 ends in under 5 minutes | Backlog 0000034 |
