---
title: "Backlog Entry: 0000045 - Remove the hub"
summary: "Removes the hub session, its launchd supervisor, and its skill, because the human doesn't want phone control."
status: "open"
priority: "medium"
theme: "hub"
---
# Backlog Entry: 0000045 - Remove the hub

**Source feature:** none (human request)

**Source phase:** none (human request)

**Deferral source:** human request

**Date filed:** 2026-11-27

---

## Problem

The hub lets the phone app launch new sessions through Remote Control. The human treats that as an attack vector and doesn't want phone control. The hub also leaves an empty Claude Code window open, and launchd reopens it within 60 seconds if someone closes it.

## Suggested Action

Remove these parts:

- The `hub` component and the `ccl hub` command
- The launchd job `com.ccl.hub-supervisor` and its plist
- The hub folder, with its `CLAUDE.md`, settings, and `ccl` skill
- `hub-health.json` and `logs/hub-supervisor.log`
- The hub flag in `sessions.json`, and the hub exclusion in `close --all` and `snapshot`

`ccl install` and `ccl uninstall` remove the old plist and hub files from an earlier install. `ccl doctor` drops the hub checks.

Observable conditions:

- After `ccl install` on a Mac with the old hub, `launchctl print gui/{uid}/com.ccl.hub-supervisor` finds no job.
- After the install, the data folder holds no `hub/` folder, no `hub-health.json`, and no supervisor log.

## Why Deferred

The TUI in entry 0000044 replaces the hub's local role, so the removal should ship with or after it.
