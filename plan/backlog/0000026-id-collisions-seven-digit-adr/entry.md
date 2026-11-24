---
title: "Backlog Entry: 0000026 - Renumber colliding seven-digit ADR ids"
summary: "id-collisions.mjs ignores ADR files that carry seven-digit numbers, so two steps that reserve one ADR id collide with no renumbering."
status: "open"
priority: "medium"
theme: "initiative"
---
# Backlog Entry: 0000026 - Renumber colliding seven-digit ADR ids

**Source feature:** 0000008-repo-catalogue

**Source phase:** P4

**Deferral source:** discovered mid-flight

**Date filed:** 2026-11-23

---

## Problem

`ravintio-zero/scripts/id-collisions.mjs` matches ADR files with `^docs/adr/(\d{4})-`. This repo names ADRs with seven digits, as in `docs/adr/0000003-registry-owns-sessions-file.md`. The module found no collision when step 4 and step 3 both added ADR 0000003 and 0000004. The agent renumbered the step 4 files by hand.

## Suggested Action

Accept four to seven digits in `ADR_FILE`, and keep the width of the existing number when it renames a file. Add a test with two seven-digit ADRs that share a number.

## Why Deferred

The fix edits a pack script, and this step edits no pack file. The retrospective `plan/retrospectives/0000008-repo-catalogue-2026-11-23.md` names this entry.
