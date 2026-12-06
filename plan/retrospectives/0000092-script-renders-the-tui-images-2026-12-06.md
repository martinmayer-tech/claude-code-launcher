---
title: "Retrospective: 2026-12-06 - a script renders the TUI images"
summary: "A review of step 3 of initiative 0000089."
status: "open"
---
# Retrospective: 2026-12-06 - a script renders the TUI images

**Mode:** run
**Subject:** 0000092-script-renders-the-tui-images
**Date:** 2026-12-06

## Summary

The step shipped a script that renders captured TUI frames. One change followed a missed time target. A stale backlog index later failed CI on the closing push and stopped the step once. See the [postmortem](../postmortems/2026-12-06-stale-backlog-index-stop-in-step-3.md).

## What helped

- The chart rows fixed the script flags before P0 (`build-log.md`, the `Decision applied` lines).
- A timed test on the full capture set with the real `freeze` found the missed target in P2 (`build-log.md`, the `Note:` line of u1).

## What slowed the work

- The first script took 53 seconds for 52 captures, over the 30-second target. The chart row for the criterion expected a few seconds and named no set size (`plan/_archive/0000089-ccl-backlog-sweep-initiative-2026-12-06/initiative.md`, Criteria).
- The `gate-write` hook rejected two P0 commands that wrote files before the sentinel or the design existed. The log holds no line, so this record is the only trace.
- One shell command read from an open stdin and ran for about two minutes before the agent stopped it. The log holds no line.
- The prose hook rejected the P3 evidence commit for passive phrases. The log holds no line.
- The `block-forced-add` hook rejected an archive command, and `git rm` then refused a modified build log. The log holds no line.
- The ship changelog again replaced the iteration log, because both skills name one path (commits `docs(0000092): describe the render script` and `docs(0000092): write the changelog and the build summary`). The retrospective of 0000091 already filed this.

## Keep

- Run a time target against the real tool and the full input set (`src/tui/render_script_test.go`).

## Change

- State when an initiative step appends and commits the CI marker, so the archive command meets a clean file.

## Actions

| Change | Owner | Lives in | Verified by | Filed as |
|--------|-------|----------|-------------|----------|
| Order the CI marker before the archive | pack | `ravintio-ship` in the pack repo | A test that reads the order in the skill | Backlog entry 0000795 in the pack repo, uncommitted, naming this run |
