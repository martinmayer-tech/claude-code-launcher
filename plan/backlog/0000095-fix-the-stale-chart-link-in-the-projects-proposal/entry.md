---
title: "Backlog Entry: 0000095 - Fix the stale chart link in the projects proposal"
summary: "The projects root-setting proposal cites plan/current-initiative/initiative.md, which no longer holds initiative 0000089."
status: "open"
priority: "low"
theme: "docs"
---
# Backlog Entry: 0000095 - Fix the stale chart link in the projects proposal

**Source feature:** 0000089-ccl-backlog-sweep

**Source phase:** I-E Delivery

**Deferral source:** discovered mid-flight

**Date filed:** 2026-12-06

---

## Problem

Line 18 of `src/projects/docs/migrations/proposed-projects-root-setting.md` cites row 1 of `## Schema changes` in `plan/current-initiative/initiative.md`. Delivery moved that chart to `plan/_archive/0000089-ccl-backlog-sweep-initiative-2026-12-06/initiative.md`. The `gate-write` hook blocked the coordinator from editing the file at delivery. Entry 0000088 fixed the same kind of link in the registry docs.

## Suggested Action

Point the link at `plan/_archive/0000089-ccl-backlog-sweep-initiative-2026-12-06/initiative.md`. The check is that `grep -rn "plan/current-initiative" src` finds no match. Zero entry 0000798 covers the pack gap that lets a step write the link.

## Why Deferred

Retrospective `plan/retrospectives/0000089-ccl-backlog-sweep-initiative-2026-12-06.md` found it at delivery, after every step had merged.
