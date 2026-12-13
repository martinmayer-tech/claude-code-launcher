---
title: "Backlog Entry: 0000125 - Resumed sessions show twice"
summary: "A session that ccl opened and the human then resumed into another conversation shows as two running rows."
status: "open"
priority: "medium"
theme: "registry"
---
# Backlog Entry: 0000125 - Resumed sessions show twice

**Source feature:** 0000114-ccl-knows-where-work-stands

**Source phase:** I-C Run

**Deferral source:** human report

**Date filed:** 2026-12-13

---

## Problem

The human opens a session with ccl, then resumes another conversation inside it. ccl then lists two running rows for one Claude process.

ccl starts the process as `claude --session-id {X}`. A resume inside it keeps that command line. Claude Code then writes the new session id `{Y}` to `~/.claude/sessions/{pid}.json`.

Two checks disagree:

- `Reconcile` in `src/registry/reconcile.go` reads the command line. It still finds `{X}`, so the ccl entry stays running.
- `External` in `src/registry/external.go` hides a session file only when an entry holds its session id. No entry holds `{Y}`, so the same process also shows as an external session.

On 2026-12-13, three live processes showed this. Each ran `claude --session-id {X}`, and its session file named a different id. No live process ran `claude --resume`, so nothing showed whether the `ccl resume` path fails. Check it too. `ccl resume` records the old id, and Claude Code may write a new one.

## Suggested Action

Match the session file to the ccl entry by process, not only by session id:

1. In `External`, also hide a session file whose pid runs on the tty of a ccl entry.
2. Let the ccl entry follow the session id in that file, so status, waiting time, and resume use the current conversation.

Add a test with one entry for `{X}` and a session file for the same pid that names `{Y}`. The test expects one row.

## Why Deferred

The human reported it during initiative 0000114 while its last two steps waited on CI. No running step owns this change.
