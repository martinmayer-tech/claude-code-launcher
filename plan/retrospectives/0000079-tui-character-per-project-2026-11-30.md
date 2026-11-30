---
title: "Retrospective: 2026-11-30 - More animation for the TUI characters"
summary: "A blameless review of step 3 of initiative 0000076, and the change it files."
status: "open"
---
# Retrospective: 2026-11-30 - More animation for the TUI characters

> Path: `plan/retrospectives/0000079-tui-character-per-project-2026-11-30.md`. Written by `ravintio-retrospective`.

**Mode:** run
**Subject:** 0000079-tui-character-per-project
**Date:** 2026-11-30

## Summary

The step replaced a character for each project with more animation of the existing cast. It added idle actions, status transitions, row offsets, and a sprite pane. The run took 17 minutes with 0 self-corrections and green CI on the first push.

## What helped

- The queue item set the new scope and its criteria in one place, so P0 needed no question (`build-log.md` in the archive, the `Queue:` line).
- The `captureStates` helper turned 16 new states into images with no new tooling (`src/tui/capture_test.go`).
- One pose type, with a face and a sprite on one index, let a single timeline drive both views (`src/tui/characters.go`).

## What slowed the work

- The queue item renamed the step, but the chart row kept the old title. The merge queue's title check rejects the new PR title (`node ravintio-zero/scripts/merge-queue.mjs title --step 3`).
- The gate-write hook blocked a command that used a relative path after a `cd`, and `git add` with a variable hit the forced-add guard. Each cost one retry.
- `prose-check` rejected four commits for long sentences and passives in plan files and docs.
- The `freeze` font draws `ᴗ`, `ω`, and `｡` as boxes, so the one-line faces show boxes in the images (`verification-report.md`).

## Keep

- A queue item that states the new scope and the criteria it replaces.
- ASCII glyphs in the sprites, because the image font draws them.

## Change

- Make a queue item that renames a step also name the new chart title, so the PR title check can pass.

## Actions

| Change | Owner | Lives in | Verified by | Filed as |
|--------|-------|----------|-------------|----------|
| Name the new chart title in a scope-change queue item | pack maintainers | `ravintio-zero/standards/roadmap-standards.md`, I-C Run | A renamed step passes `merge-queue.mjs title` | `plan/backlog/0000084-queue-scope-change-updates-the-chart-title/entry.md` |
