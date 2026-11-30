---
title: "Backlog Entry: 0000085 - A script renders the TUI images"
summary: "Each TUI step renders its captured frames to PNG by hand. A script in scripts/ would hold the freeze flags and the stdin fix."
status: "open"
priority: "low"
theme: "tui"
---
# Backlog Entry: 0000085 - A script renders the TUI images

> Path: `plan/backlog/0000085-script-renders-the-tui-images/entry.md`.

**Source feature:** 0000080-colourful-tui

**Source phase:** P2

**Deferral source:** discovered mid-flight

**Date filed:** 2026-11-30

---

## Problem

Steps 2 to 4 of initiative 0000076 each wrote a throwaway shell loop to render the captured frames with `freeze`. Step 4 lost about two minutes when the loop waited on stdin, because `freeze` reads stdin when a script runs it with no terminal. The loop also needed a separate theme and background for the light images. Each step reinvents these flags.

Observable condition: one script renders every `.ansi` capture to PNG and ends with exit 0 in under 30 seconds.

## Suggested Action

Add `scripts/render-tui-images.sh {capture dir} {output dir}`. It passes `< /dev/null`, uses `--theme github` and a white background for `light-*` files, and sets the width and height for 100 by 30 cells. The chart's `TUI images` decision row then names the script.

## Why Deferred

The step builds a colour feature. A rendering script is a separate tool. Source: retrospective `plan/retrospectives/0000080-colourful-tui-2026-11-30.md`.
