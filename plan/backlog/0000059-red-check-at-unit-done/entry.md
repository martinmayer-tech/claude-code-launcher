---
title: "Backlog Entry: 0000059 - Check RED and GREEN lines at each unit Done line"
summary: "Run the rule 7 check of build-log-check.mjs when an inline unit logs its Done line, so a missing RED surfaces in P2 and not in P3."
status: "parked"
priority: "medium"
theme: "pipeline-checks"
---
# Backlog Entry: 0000059 - Check RED and GREEN lines at each unit Done line

**Source feature:** 0000051-remove-repo-search

**Source phase:** P3

**Deferral source:** discovered mid-flight

**Date filed:** 2026-11-28

---

## Problem

In step 3, unit U-cli logged `Done:` with no `RED:` and no `GREEN:` line. The agent wrote code before its tests and recorded the departure. `build-log-check.mjs` rule 7 found the gap only at P3, after P2 closed. A fix then needed late RED lines and a new test.

Source retrospective: `plan/retrospectives/0000051-remove-repo-search-2026-11-28.md`.

## Suggested Action

Run the rule 7 check for one unit when its `Done:` line lands in P2. A unit with no RED line then stops before the next unit starts.

## Why Deferred

The change edits a pack script and the P2 flow. It needs its own design and sits outside the repos removal.

## Moved

The problem sits in the RAVINTIO Zero pack, so RAVINTIO Zero entry 0000648 tracks it. Delivery of initiative 0000041 parked this entry on 2026-11-28.
