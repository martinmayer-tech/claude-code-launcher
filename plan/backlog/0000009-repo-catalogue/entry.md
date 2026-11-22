---
title: "Backlog Entry: 0000009 - Repo catalogue"
summary: "Repo catalogue"
status: "open"
priority: "high"
theme: "initiative"
---
# Backlog Entry: 0000009 - Repo catalogue

**Source feature:** none (human request)

**Source phase:** none (human request)

**Deferral source:** human request

**Date filed:** 2026-11-22

---

## Problem

The phone user names a repo by a short name. `ccl` must resolve it to exactly one local git repo, or refuse.

## Suggested Action

Add a `repos` component that owns the repo config, with roots defaulting to `~/d` and `CCL_ROOTS` overriding them. Scan the roots for folders that hold `.git`. Match on an exact name first, then on a unique prefix. Fail on an ambiguous match, and never guess. Names must match `^[A-Za-z0-9._-]+$`. Add `ccl repos [--json]`.

## Observable condition

`ccl repos --json` lists the git repos under the roots. An ambiguous prefix exits non-zero and names the candidates.

## Why Deferred

Charted as a step of initiative 0000001-initial-build, which runs each step as its own feature.
