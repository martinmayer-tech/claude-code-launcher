---
title: "Retrospective: 2026-11-29 - CLI help and TUI v2"
summary: "A blameless review of initiative 0000063, its three steps, and the changes it files."
status: "open"
---
# Retrospective: 2026-11-29 - CLI help and TUI v2

> Path: `plan/retrospectives/0000063-cli-help-and-tui-v2-initiative-2026-11-29.md`. Written by `ravintio-retrospective`.

**Mode:** initiative
**Subject:** 0000063-cli-help-and-tui-v2
**Date:** 2026-11-29

## Summary

All three charted steps shipped as minor bumps, from v0.19.0 to v0.21.0. The steps ran for about 48 minutes in all. One stop on a dev tool install held step 2 for 2 hours 51 minutes while it waited for the human.

## What helped

- The chart's decision rows answered every design fork in steps 1 and 3, so neither step asked a question (step build logs, `Decision applied` lines).
- The chart's schema row for the `waiting` value let step 3 write its migration proposal with no stop (`src/registry/docs/migrations/proposed-waiting-status.md`).
- Step 2 saved its frames as text before the port. The stop cost no rework, and the images rendered within a minute of the install (`plan/_archive/0000065-tui-bubbletea-v2-2026-11-29/build-log.md`, `Done: U-before` and `Resolved:` lines).
- A one-row coordinator PR (#47) cleared the stop with no edit to the step.

## What slowed the work

- The chart's only install command for `freeze` failed on this Mac, because its Command Line Tools were too old for Xcode 27.0 (`plan/postmortems/2026-11-29-freeze-install-stop-in-step-2.md`).
- The prose check blocked plan documents and fork lines on their first commit in every step (step retrospectives 0000064, 0000065, and 0000066).
- The `freeze` default font draws some kaomoji glyphs as boxes and shifts a border in the waiting image (`plan/_archive/0000066-tui-piyo-and-waiting-2026-11-29/build-log.md`, `Finding:` line).

## Initiative questions

1. Charted versus shipped (steps, bumps, versions): all three steps shipped as charted, each with a minor bump: v0.19.0 (#46), v0.20.0 (#48), and v0.21.0 (#49). Step 2 needed no `ccl-tui` fallback, because Bubble Tea v2 sends no start-up query. Step 3 shipped the waiting state, because Claude Code 2.1.332 reports one.
2. Friction that repeated across steps: the prose check rejected first commits in all three steps. Backlog entries 0000067 and 0000069 cover it.
3. Each stop and how long each step took:
   - Step 1 took 11 minutes, from 16:11 to 16:22, with no stop.
   - Step 2 took 3 hours 11 minutes, from 16:23 to 19:34. About 20 minutes of that was work. The `freeze` stop ran from 16:35 to 19:26. The human then approved `go install` of `freeze` v0.2.2.
   - Step 3 took 17 minutes, from 19:37 to 19:54, with no stop.
4. Initiative tooling gaps:
   - `initiative-activate.mjs` read `no checks reported` as a failed check on PR #45 and printed a `Blocked:` line. The coordinator finished the merge (backlog entry 0000071).
   - At 16:31, step 2 rewrote its own `Blocked:` line to a `Finding:` line. The driver saw no live stop, and the step ran on until it stopped again at 16:35 (backlog entry 0000070).
   - `initiative-status.mjs` reads the local checkout, which can't pull while the driver holds the lock. It showed 0 steps merged after step 1 had merged. No entry, because the chart on `origin` held the right count.

## Keep

- Chart decision rows that settle each known fork before the run (step build logs, `Decision applied` lines).
- Capturing text frames before a visual change, so the images survive a tool stop (step 2 build log, `Done: U-before`).

## Change

- The driver keeps a `Blocked:` line live until a `Resolved:` line follows, even if a step edits the line (backlog entry 0000070).
- Activation waits for checks to register before it watches them (backlog entry 0000071).
- Chart install commands get a test on the host and a named fallback (backlog entry 0000068, from step 2).

## Actions

| Change | Owner | Lives in | Verified by | Filed as |
|--------|-------|----------|-------------|----------|
| Keep a rewritten `Blocked:` line live | pack maintainers | `ravintio-zero/scripts/initiative-run.mjs` | A test that edits a `Blocked:` line out of a step log | 0000070, naming this retrospective |
| Wait for checks to register at activation | pack maintainers | `ravintio-zero/scripts/initiative-activate.mjs` | A test with a first `no checks reported` result | 0000071, naming this retrospective |
