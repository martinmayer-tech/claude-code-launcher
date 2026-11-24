---
title: "Backlog Entry: 0000029 - Empty-input prompt in the requirement template"
summary: "Ask for an empty-input acceptance criterion for each command that prints a list."
status: "open"
priority: "medium"
theme: "pack-templates"
---
# Backlog Entry: 0000029 - Empty-input prompt in the requirement template

**Source feature:** 0000016-snapshot-restore

**Source phase:** P3

**Deferral source:** discovered mid-flight

**Date filed:** 2026-11-24

---

## Problem

`ccl restore` printed a blank first line for a job with no sessions. No acceptance criterion named the empty list, so no test ran that case. Execution verification found it in P3. The postmortem is `plan/postmortems/2026-11-24-restore-blank-line-for-empty-job.md`, and the retrospective is `plan/retrospectives/0000016-snapshot-restore-2026-11-24.md`.

## Suggested Action

Add a line to `ravintio-zero/templates/requirement.template.md`. It asks the author for one acceptance criterion on the empty input of each list output.

## Observable condition

A new requirement file made from the template holds a prompt for the empty-input case.

## Why Deferred

The change edits a pack template. Step 8 covers `ccl snapshot` and `ccl restore` only.
