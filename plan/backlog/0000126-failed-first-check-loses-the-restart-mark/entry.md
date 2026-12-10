---
title: "Backlog Entry: 0000126 - A failed first check loses the restart mark"
summary: "If the first reconcile after a boot cannot list windows, the session never gets the restart mark."
status: "open"
priority: "medium"
theme: "sessions"
---
# Backlog Entry: 0000126 - A failed first check loses the restart mark

**Source feature:** 0000121-reopen-sessions-after-a-restart

**Source phase:** P2

**Deferral source:** deliberate scope decision

**Date filed:** 2026-12-10

---

## Problem

`Reconcile` stores `unknown` when the window list or `ps` fails, and stamps `updatedAt`. The later change to `exited` does not set `endedAtRestart`. Terminal restores windows after a reboot, so the first check can fail.

## Suggested Action

Keep `updatedAt` on a change to `unknown`, and let a later `exited` set the mark.

## Why Deferred

The chart row for step 3 limits the mark to `running`, `waiting`, and `window-lost`. Risk R-001 records it.
