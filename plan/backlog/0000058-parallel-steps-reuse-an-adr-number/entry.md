---
title: "Backlog Entry: 0000058 - Parallel steps reuse an ADR number"
summary: "Steps 1 and 6 of initiative 0000041 each reserved ADR number 0000023, so docs/adr holds two files with that number."
status: "parked"
priority: "medium"
theme: "pipeline"
---
# Backlog Entry: 0000058 - Parallel steps reuse an ADR number

**Source feature:** 0000050-remote-control-setting

**Source phase:** P4

**Deferral source:** discovered mid-flight

**Date filed:** 2026-11-27

---

## Problem

Two steps of initiative 0000041 ran at the same time. Each reserved an ADR number from `docs/adr/.next-id` in its own worktree. Step 1 wrote `0000023-projects-component-owns-project-config.md`. Step 6 wrote `0000023-prune-launchers-by-window-title.md`. Both reached the initiative branch, and `docs/decisions-index.md` lists `ADR-0000023` twice.

## Suggested Action

Make the counter safe across worktrees. Read the counter from `$RAVINTIO_INITIATIVE_ROOT` under the concurrent driver, as the backlog counter does. Then renumber one of the two ADRs and update its links.

## Why Deferred

The fix edits a pack script and renames an ADR that another step owns. A step that builds a feature must not do either.

## Moved

The problem sits in the RAVINTIO Zero pack, so RAVINTIO Zero entry 0000598 tracks it. Delivery of initiative 0000041 parked this entry on 2026-11-28.
