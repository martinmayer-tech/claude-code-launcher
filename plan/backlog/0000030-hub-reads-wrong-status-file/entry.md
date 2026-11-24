---
title: "Backlog Entry: 0000030 - Hub reads the wrong update status file"
summary: "The hub reads update-status.json, but lifecycle writes update.json, so the hub never shows the update status."
status: "open"
priority: "high"
theme: "initiative"
---
# Backlog Entry: 0000030 - Hub reads the wrong update status file

**Source feature:** none (human request)

**Source phase:** none (human request)

**Deferral source:** retrospective `plan/retrospectives/0000001-initial-build-initiative-2026-11-24.md`

**Date filed:** 2026-11-24

---

## Problem

`src/cli/hub.go` line 45 passes `update-status.json` as the hub's status file. `src/lifecycle/status.go` line 14 writes `update.json`. No component writes `update-status.json`, so `ccl hub start` never reports the result of the last update. Steps 10 and 9 ran in parallel and chose different names. The step 11 and step 12 retrospectives both record the gap.

## Suggested Action

Make the hub read the file that `lifecycle` writes. Export the name or a path function from `lifecycle`, and call it from `src/cli/hub.go`, so the two can't drift again. Update the `hub` docs that name `update-status.json`.

## Observable condition

A test writes a status through `lifecycle` and checks that `ccl hub start` with fakes prints it.

## Why Deferred

Found at I-E Delivery, after the last step merged.
