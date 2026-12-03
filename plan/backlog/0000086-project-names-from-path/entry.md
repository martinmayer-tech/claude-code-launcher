---
title: "Backlog Entry: 0000086 - Name projects after their path under the projects folder"
summary: "ccl project add names a project after its last folder only, so nested folders get generic names such as app or docs."
status: "open"
priority: "medium"
theme: "projects"
---
# Backlog Entry: 0000086 - Name projects after their path under the projects folder

**Source feature:** none (human request)

**Source phase:** none (human request)

**Deferral source:** human request

**Date filed:** 2026-12-01

---

## Problem

`addProject` in `src/cli/project.go` sets the default name to `filepath.Base(folder)`. A nested folder then gets a generic name that hides its repo. On 2026-12-01 the human renamed eight projects by hand for this reason. Examples:

- `~/d/breathing-space/app` became `app`, and the human wants `breathing-space-app`.
- `~/d/ravintio/zero` became `zero`, and the human wants `ravintio-zero`.
- `~/d/rapid-roundup/rapid-research` became `rapid-research`, and the human wants `rapid-roundup-rapid-research`.

The rule the human gave: build the name from the path after `d/`, and join the parts with hyphens. A folder directly under `d/` keeps its own name.

## Suggested Action

Add a projects folder to the config, with `~/d` as the default. If the new folder sits under it, the default name joins each part of the relative path with a hyphen. Otherwise the name stays the folder name. `--name` still overrides it. Tests cover a nested folder, a folder directly under the projects folder, and a folder outside it.

## Why Deferred

The human asked for an entry after the renames. No initiative is active, so the change waits for the next chart.
