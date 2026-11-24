---
title: "Backlog Entry: 0000017 - Snapshot, close all, and restore"
summary: "Snapshot, close all, and restore"
status: "open"
priority: "high"
theme: "initiative"
---
# Backlog Entry: 0000017 - Snapshot, close all, and restore

**Source feature:** none (human request)

**Source phase:** none (human request)

**Deferral source:** human request

**Date filed:** 2026-11-22

---

## Problem

Restart, update, and reboot all need one safe way to close every session and reopen it later.

## Suggested Action

Add a `lifecycle` component that owns the job state file. A job writes a snapshot of the running sessions first, then closes them, then reopens each one by resume. The job writes each phase (`snapshotted`, `closed`, `reopening`, `done`) atomically before the next action. It holds an exclusive lock with its pid and start time, and it reclaims a stale lock. Every phase is idempotent, and a half-done job finishes on the next run. The job skips and reports a missing repo. Add `ccl restore`.

## Observable condition

Fault-injection tests stop the job after each phase. Rerunning it reopens every snapshot session exactly once.

## Why Deferred

Charted as a step of initiative 0000001-initial-build, which runs each step as its own feature.
