---
title: "Backlog Entry: 0000128 - Run govulncheck on the initiative branch at activation"
summary: "The initiative activation stage does not run the CI gates, so an inherited advisory stops each step PR."
status: "open"
priority: "medium"
theme: "initiative"
---
# Backlog Entry: 0000128 - Run govulncheck on the initiative branch at activation

**Source feature:** 0000121-reopen-sessions-after-a-restart

**Source phase:** P4

**Deferral source:** discovered mid-flight

**Date filed:** 2026-12-13

---

## Problem

Advisory GO-2026-7038 failed the `gates` job on PR 96 at `govulncheck`. The step stopped for three days until the initiative branch pinned Go 1.27.5. Every step PR inherits such a failure. Source: `plan/retrospectives/0000121-reopen-sessions-after-a-restart-2026-12-13.md`.

## Suggested Action

At I-B Activate, run `govulncheck ./...` and the other CI gates on the new initiative branch. If a gate fails, stop before step 1 and name the owner of the fix.

## Why Deferred

The activate stage lives in the initiative tooling, which a feature step does not own.
