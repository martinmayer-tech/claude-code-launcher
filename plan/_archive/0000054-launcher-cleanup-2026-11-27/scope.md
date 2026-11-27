---
title: "Scope - Launcher cleanup and doctor auth detail"
summary: "Defines explicit boundaries of what is in scope and out of scope."
status: "active"
version: "0.1.0"
---
# Scope - Launcher cleanup and doctor auth detail

**Skill:** [plan](../skills/ravintio-plan/SKILL.md)
**Feature:** 0000054-launcher-cleanup
**Version:** 0.12.5

## In Scope

- A prune of stale launcher files in the `terminal` component, called from `ccl list` and `ccl close`.
- A keep set in the `sessions` component, built from live windows and reconciled entries.
- A parsed `claude-auth` detail in the `cli` component.

## Out of Scope

- A registry field that records the launcher path.
- Any change to `ccl open` or `ccl resume`.
- A prune that runs on a timer.

## Deferred

- Nothing deferred.
