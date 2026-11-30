---
title: "Backlog Entry: 0000081 - Unit marker format in the implement skill"
summary: "build-log-check rejects a RED or GREEN line that carries detail text. The implement skill does not say so."
status: "open"
priority: "low"
theme: "pipeline"
---
# Backlog Entry: 0000081 - Unit marker format in the implement skill

**Source feature:** 0000077-project-add-config-only

**Source phase:** P4

**Deferral source:** discovered mid-flight

**Date filed:** 2026-11-30

---

## Problem

The chart row for inline units says to log `RED:` and `GREEN:` lines. The agent added detail text to each line, such as `RED: U-code, REQ-001: TestX fails`. `build-log-check.mjs` reads the unit name up to the timestamp and found no matching `RED: U-code` line. The agent fixed 5 lines at ship. The retrospective is `plan/retrospectives/0000077-project-add-config-only-2026-11-30.md`.

## Suggested Action

1. Add the exact form `- RED: {unit} ({ISO-8601 timestamp})` and `- GREEN: {unit} ({ISO-8601 timestamp})` to the inline-unit rule in `.claude/skills/ravintio-implement/SKILL.md`.
2. Say that detail goes on a separate indented line.
3. Run `build-log-check.mjs` at the end of P2, not only at ship.

## Why Deferred

A step cannot change pack skills mid-run without a chart row. Suggested bump: patch.
