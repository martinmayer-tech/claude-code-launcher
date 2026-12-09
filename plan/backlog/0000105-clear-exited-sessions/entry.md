---
title: "Backlog Entry: 0000105 - Clear exited sessions"
summary: "Exited entries stay in the registry for good, so ccl list and the TUI fill with sessions that ended long ago."
status: "open"
priority: "medium"
theme: "sessions"
---
# Backlog Entry: 0000105 - Clear exited sessions

**Source feature:** none (human request)

**Source phase:** none (human request)

**Deferral source:** human request

**Date filed:** 2026-12-09

---

## Problem

On 2026-12-09, `ccl list` showed 18 entries, and every one read `exited`. The entries `app`, `app-2`, and `app-3` all point at one folder. No command removes an exited entry. `ccl close` and `ccl list` prune launcher files only (`src/cli/docs/interface-contract.md`).

## Suggested Action

- `ccl list --prune` removes every `exited` entry and prints each name it removed.
- In the TUI sessions pane, `x` removes the selected session when it reads `exited`, after a confirming second press, as `c` does for close.
- `ccl list` and the TUI drop an `exited` entry whose `updatedAt` is more than 7 days old.
- A `running`, `waiting`, `window-lost`, or `unknown` entry is never removed.

The check: a test registry holds one exited entry 8 days old, one exited entry 1 day old, and one running entry. After `ccl list`, only the last two remain. After `ccl list --prune`, only the running entry remains.

## Why Deferred

Filed at the human's request for initiative 0000102.
