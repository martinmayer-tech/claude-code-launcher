---
title: "Backlog Entry: 0000023 - Hub supervisor"
summary: "Hub supervisor"
status: "open"
priority: "high"
theme: "initiative"
---
# Backlog Entry: 0000023 - Hub supervisor

**Source feature:** none (human request)

**Source phase:** none (human request)

**Deferral source:** human request

**Date filed:** 2026-11-22

---

## Problem

If the hub window closes or crashes, the phone loses its only way in.

## Suggested Action

Add a login launch agent that runs `ccl hub ensure` at load and on a timer. It reopens the hub only when the registry, tty, and process checks show it gone. It backs off, with at most 3 starts in 10 minutes, then writes `hub unhealthy` to the status file. It takes the lifecycle lock, so it never races an update. `ccl` doesn't manage sleep. The human's own `caffeinate` keeps the Mac awake.

## Observable condition

With fakes, a missing hub reopens once. A fourth failure within 10 minutes writes `hub unhealthy` and opens nothing.

## Why Deferred

Charted as a step of initiative 0000001-initial-build, which runs each step as its own feature.
