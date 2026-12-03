---
title: "Backlog Entry: 0000088 - Fix a stale initiative link in the registry docs"
summary: "proposed-waiting-status.md links to plan/current-initiative/, which the 0000076 archive moved."
status: "open"
priority: "low"
theme: "docs"
---
# Backlog Entry: 0000088 - Fix a stale initiative link in the registry docs

**Source feature:** none (initiative 0000076 delivery)

**Source phase:** I-E Delivery

**Deferral source:** discovered mid-flight

**Date filed:** 2026-12-03

---

## Problem

`src/registry/docs/migrations/proposed-waiting-status.md` links to `plan/current-initiative/`. The 0000076 delivery moved that chart to `plan/_archive/0000076-tui-projects-and-colour-initiative-2026-11-30/`. The archive step updated links under `plan/` only. The `gate-write` hook blocks coordinator edits under `src/`, so the coordinator left the link as it was.

## Suggested Action

Point the link at the archived chart. The next step that touches `src/registry/` can carry the fix.

## Why Deferred

The fix edits a file under `src/`, which only a step may change.
