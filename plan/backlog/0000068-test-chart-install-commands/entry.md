---
title: "Backlog Entry: 0000068 - Test chart install commands"
summary: "Test each pre-approved install command on the host when a chart is written, and name a fallback."
status: "open"
priority: "low"
theme: "initiative-charting"
---
# Backlog Entry: 0000068 - Test chart install commands

**Source feature:** 0000065-tui-bubbletea-v2

**Source phase:** P3

**Deferral source:** discovered mid-flight

**Date filed:** 2026-11-29

---

## Problem

The chart for initiative 0000063 pre-approved `brew install charmbracelet/tap/freeze` for the dev tool `freeze`. The command failed on outdated Command Line Tools. No row named a fallback, so step 2 stopped at P3 for about 2 hours 49 minutes. See `plan/postmortems/2026-11-29-freeze-install-stop-in-step-2.md` and `plan/retrospectives/0000065-tui-bubbletea-v2-2026-11-29.md`.

## Suggested Action

When the chart stage records an install command in `## Decisions`, run a dry check on the host and add a second command as the fallback.

## Why Deferred

The change belongs to the chart stage of the pack, not to the TUI port.
