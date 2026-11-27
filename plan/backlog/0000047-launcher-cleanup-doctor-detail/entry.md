---
title: "Backlog Entry: 0000047 - Launcher cleanup and doctor auth detail"
summary: "Removes launcher scripts of ended sessions, and makes the claude-auth doctor detail readable."
status: "open"
priority: "low"
theme: "maintenance"
---
# Backlog Entry: 0000047 - Launcher cleanup and doctor auth detail

**Source feature:** none (human request)

**Source phase:** none (human request)

**Deferral source:** human request

**Date filed:** 2026-11-27

---

## Problem

The entry holds two small faults:

- **Old launchers:** `~/Library/Application Support/ccl/launchers/` keeps one shell launcher for each session that `ccl` ever opened. On 2026-11-27 it held four launchers while one session was open. Nothing removes a launcher after its session ends.
- **Doctor detail:** `ccl doctor` prints `ok   claude-auth: {`. The check passes, but the detail shows the first line of the JSON from `claude auth status`.

## Suggested Action

- When `ccl close` or `ccl list` finds a session that has ended, remove its launcher. Leave any launcher whose session still runs.
- Parse the JSON from `claude auth status` and print a detail such as `logged in with claude.ai`.

Observable conditions:

- With the fake adapter, a launcher whose session has ended is gone after the next `ccl list`, and a running session's launcher stays.
- With a fake `claude` that prints the real JSON, the `claude-auth` detail reads `logged in with claude.ai`.

## Why Deferred

Neither fault blocks use. Both came up after initiative 0000031 shipped.
