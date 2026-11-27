---
title: "Backlog Entry: 0000043 - Remote Control as a per-project setting"
summary: "Makes --remote-control a setting in each project's config folder, off by default."
status: "open"
priority: "high"
theme: "projects"
---
# Backlog Entry: 0000043 - Remote Control as a per-project setting

**Source feature:** none (human request)

**Source phase:** none (human request)

**Deferral source:** human request

**Date filed:** 2026-11-27

---

## Problem

`ccl open` and `ccl resume` always start Claude Code with `--remote-control`. Anyone who controls the phone app can then drive every session that `ccl` opens. The human treats this as an attack vector and wants to choose it for each project.

## Suggested Action

Store the setting in a `remote-control` file in the project's config folder from entry 0000042. A missing file means off.

- `ccl open` and `ccl resume` pass `--remote-control` only when the setting is on.
- A command sets it, such as `ccl project set {name} remote-control on`.
- `ccl list` shows whether each session runs with Remote Control.

Observable conditions:

- With the fake adapter, `ccl open` for a project with no `remote-control` file launches Claude Code without `--remote-control`.
- After the setting turns on, the next `ccl open` passes `--remote-control`.

## Why Deferred

It depends on the project config folder in entry 0000042.
