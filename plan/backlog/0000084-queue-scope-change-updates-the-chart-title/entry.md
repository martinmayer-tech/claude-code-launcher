---
title: "Backlog Entry: 0000084 - A scope-change queue item names the new chart title"
summary: "A queue item can rename a step in its text, but the merge queue reads the title from the chart. The renamed PR title then fails the title check."
status: "open"
priority: "medium"
theme: "initiative"
---
# Backlog Entry: 0000084 - A scope-change queue item names the new chart title

**Source feature:** 0000079-tui-character-per-project

**Source phase:** P4

**Deferral source:** discovered mid-flight

**Date filed:** 2026-11-30

---

## Problem

The queue item `step-3-more-animation` told step 3 to use the title "More animation for the TUI characters" in the PR. The chart row for step 3 still holds "A character for each project". `node ravintio-zero/scripts/merge-queue.mjs title --step 3` expects the chart title, and a step never edits the chart. The renamed PR title cannot pass the title check. The retrospective is `plan/retrospectives/0000079-tui-character-per-project-2026-11-30.md`.

## Suggested Action

1. Say in the I-C Run queue rule that an item which renames a step also carries a `**Chart title:**` line.
2. Make the coordinator write that title into the chart row before it clears the item.
3. Check at the PR step that the PR title matches the chart row, and stop with a `Blocked:` line if it does not.

## Why Deferred

Step 3 raised the PR with the new title, as the queue item says. The chart row needs the coordinator's edit, and a change to the queue rules needs its own step.
