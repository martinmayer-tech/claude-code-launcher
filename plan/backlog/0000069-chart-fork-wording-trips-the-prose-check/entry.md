---
title: "Backlog Entry: 0000069 - Chart fork wording trips the prose check"
summary: "A Decisions row with a passive verb blocks the build-log commit, because the build-log check needs the row text verbatim."
status: "open"
priority: "low"
theme: "pipeline"
---
# Backlog Entry: 0000069 - Chart fork wording trips the prose check

**Source feature:** 0000066-tui-piyo-and-waiting

**Source phase:** P0

**Deferral source:** discovered mid-flight

**Date filed:** 2026-11-29

---

## Problem

Check 9 of `build-log-check.mjs` needs each `Decision applied (initiative chart):` line to start with the fork text of the chart row. The fork text `freeze is not installed` holds a passive phrase.

A related gap: the chart row "Claude Code reports no waiting state" assumed an answer. The step found the state in `~/.claude/sessions`. Chart should name the file or command that settles such a fork. The pre-commit prose check blocks any commit that holds that line in `plan/current/build-log.md`. Step 3 of initiative 0000063 held the line out until the archive commit, where the prose check does not apply.

## Suggested Action

Add a line to the Chart-time decisions section of `roadmap-standards.md`. It tells Chart to word each fork with no passive verb and under 25 words. A second option is to make the prose check skip a `Decision applied` line. One observable condition: a build log that holds each fork verbatim commits with no prose finding.

## Why Deferred

The fix edits pack standards or scripts. A step that builds a feature must not edit pack files. Source: retrospective `plan/retrospectives/0000066-tui-piyo-and-waiting-2026-11-29.md`.
