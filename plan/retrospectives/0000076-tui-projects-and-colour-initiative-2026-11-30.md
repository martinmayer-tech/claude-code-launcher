---
title: "Retrospective: 2026-11-30 - TUI projects and colour"
summary: "A blameless review of initiative 0000076, its four steps, and the changes it files."
status: "open"
---
# Retrospective: 2026-11-30 - TUI projects and colour

> Path: `plan/retrospectives/0000076-tui-projects-and-colour-initiative-2026-11-30.md`. Written by `ravintio-retrospective`.

**Mode:** initiative
**Subject:** 0000076-tui-projects-and-colour
**Date:** 2026-11-30

## Summary

All four steps shipped as minor bumps, from v0.22.0 to v0.25.0, in about 94 minutes. The human changed the scope of step 3 during the run. That change caused the only stop, a 4-minute title mismatch in the merge queue.

## What helped

- The chart rows from the 0000063 retrospective held. Every unit logged a `Lint:` line, and no step edited a `Blocked:` line (step build logs, `Lint:` lines).
- A queue item carried the human's scope change to step 3 before the step started, and the step applied it in P0 (`plan/_archive/0000079-tui-character-per-project-2026-11-30/build-log.md`, `Queue:` line).
- `freeze` from `~/go/bin` rendered every image with no install stop (step 2 to 4 archives, `screenshots/`).

## What slowed the work

- The queue item renamed step 3, but the chart kept the old title. The merge queue checks titles against the chart and stopped on PR #58 (driver log at 08:38, backlog entry 0000084).
- `initiative-activate.mjs` again read `no checks reported` as a failure on PR #55 (backlog entry 0000071).
- The `freeze` font draws some kaomoji glyphs as boxes. None of the fonts in `/System/Library/Fonts/` that `freeze` loads holds them (step 2 build log, `Finding:` line).
- The watcher matched the word `Blocked` in the name of a chart rule, which made a `Decision applied` line look like a stop.

## Initiative questions

1. Charted versus shipped (steps, bumps, versions): all four steps shipped as minor bumps: v0.22.0 (#56), v0.23.0 (#57), v0.24.0 (#58), and v0.25.0 (#60). Step 3 shipped a different scope from the chart: more animation and bigger sprites, not a character per project. The human asked for that change during the run.
2. Friction that repeated across steps: the `freeze` font gap appeared in steps 2 to 4. Backlog entry 0000085 proposes a script that renders the TUI images.
3. Each stop and how long each step took:
   - Step 1 took 13 minutes, from 07:31 to 07:44, with no stop.
   - Step 2 took 25 minutes, from 07:45 to 08:10, with no stop.
   - Step 3 took 31 minutes, from 08:11 to 08:42. The title mismatch stopped the queue from 08:38 to 08:42, and coordinator PR #59 cleared it.
   - Step 4 took 22 minutes, from 08:43 to 09:05, with no stop.
4. Initiative tooling gaps:
   - A scope change through the queue doesn't update the chart title (0000084).
   - Activation reads an empty check list as a failure (0000071).
   - The status script reads the local checkout, so its merged count lags while the driver runs.

## Keep

- Queue items for scope changes, so a step reads the change before it starts (step 3 build log, `Queue:` line).
- Chart rows that carry lessons from the last retrospective, such as the `Lint:` line and the rule against editing a `Blocked:` line.

## Change

- A queue item that changes a step's scope also updates the chart before the step ships (backlog entry 0000084, from step 3).
- The human judges the new sprites in Terminal. If they need richer art, a new entry takes the redraw.

## Actions

| Change | Owner | Lives in | Verified by | Filed as |
|--------|-------|----------|-------------|----------|
| Update the chart when a queue item changes a step's scope | initiative coordinator | `ravintio-zero/skills/ravintio-initiative/SKILL.md` | A scope change with no merge-queue title stop | 0000084, from the step 3 retrospective |
