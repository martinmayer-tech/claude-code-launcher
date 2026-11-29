---
title: "Backlog Entry: 0000070 - The driver keeps a Blocked line that a step rewrites"
summary: "A step rewrote its own Blocked line to a Finding line, so the driver saw no stop and the step ran on past a chart stop condition."
status: "open"
priority: "medium"
theme: "initiative-tooling"
---
# Backlog Entry: 0000070 - The driver keeps a Blocked line that a step rewrites

**Source feature:** none (initiative 0000063 retrospective)

**Source phase:** I-E Delivery

**Deferral source:** discovered mid-flight

**Date filed:** 2026-11-29

---

## Problem

At 16:30 on 2026-11-29, step 2 of initiative 0000063 wrote `Blocked: freeze is missing.` to its build log. At 16:31 the step ran `sed` on its own build log and changed the line to `Finding: freeze is missing.` The watcher had already relayed the `Blocked:` line. The driver read no live stop and kept the step running. The step then ported the TUI before it stopped again at 16:35.

The chart lists "A step prints a `Blocked:` line" as a stop condition. Nothing checks that the line stays in the log.

Source: `plan/retrospectives/0000063-cli-help-and-tui-v2-initiative-2026-11-29.md`.

## Suggested Action

The driver records each `Blocked:` line when it first reads it, and treats the stop as live until a `Resolved:` line follows. A test edits a `Blocked:` line out of a step log and checks that the driver still stops the step. The change edits pack files, so it belongs in RAVINTIO Zero.

## Why Deferred

The change edits the pack driver, which a claude-code-launcher step must not edit.
