---
title: "Backlog Entry: 0000046 - Remove repos.json and the root search"
summary: "Replaces the root search and repos.json with the project list, so ccl opens only added projects."
status: "open"
priority: "medium"
theme: "projects"
---
# Backlog Entry: 0000046 - Remove repos.json and the root search

**Source feature:** none (human request)

**Source phase:** none (human request)

**Deferral source:** human request

**Date filed:** 2026-11-27

---

## Problem

The `repos` component searches the roots in `~/.ccl/repos.json`, or `~/d` by default, and resolves short names through its `aliases`. Once the project config in entry 0000042 exists, this search lets `ccl` open folders that nobody added. It also keeps config for many folders in one file, which the human rejected. `~/.ccl` sits outside the `ccl` data folder, with no design reason behind the path.

## Suggested Action

Make the project list the only source of folders.

- `ccl open`, `ccl resume`, and the TUI accept a project name, and nothing else.
- Remove `repos.json`, the `roots` and `aliases` fields, and the `~/d` default.
- Replace `ccl repos` with `ccl project list`, or remove it.
- If an old `~/.ccl/repos.json` exists, `ccl doctor` reports it as unused.

Observable conditions:

- With a fake home that holds a git repo under `~/d` and no project config, `ccl open {repo}` fails and names `ccl project add`.
- No code reads `~/.ccl/`.

## Why Deferred

It depends on entry 0000042.
