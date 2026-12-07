---
title: "Backlog Entry: 0000097 - Sessions match by session id"
summary: "The registry marks a stale entry running when a new session reuses its tty, and the old hub entry stays in the registry."
status: "open"
priority: "high"
theme: "sessions"
---
# Backlog Entry: 0000097 - Sessions match by session id

**Source feature:** none (human request)

**Source phase:** none (human request)

**Deferral source:** human request

**Date filed:** 2026-12-07

---

## Problem

`Registry.judge` in `src/registry/reconcile.go` finds an entry's window by its saved tty. It then counts the entry as running when any process on that tty names `claude`. It never checks the session id. After Terminal restarts, macOS hands the same tty names to new windows, so a stale entry claims an unrelated live session.

Seen on 2026-12-07 with `ccl` 0.27.1:

- The `claude-code-launcher` entry, saved on `/dev/ttys004`, flipped to `running` at 12:46:07. Session `app-2` had opened on `ttys004` two seconds earlier.
- The `hub` entry, saved on `/dev/ttys001`, reads `running`. Its folder `~/Library/Application Support/ccl/hub` no longer exists. An unrelated `claude` process runs on `ttys001`.

The TUI then shows the wrong sessions as live. `ccl close` on a stale entry would close another session's window.

The `hub` entry dates from the hub install that ADR-0000031 removed. `ccl install` deletes the hub files but keeps the entry.

## Suggested Action

Count an entry as running only when a `claude` command line on its tty holds the entry's session id. If the tty holds `claude` with another id, the entry reads `exited`. Have `ccl install` drop the `hub` entry through the registry API.

The check: with `app-2` live on `ttys004`, `ccl list` shows `claude-code-launcher` as `exited`. After `ccl install`, `ccl list` shows no `hub` entry.

## Why Deferred

Found while checking a TUI report outside a run. Filed for initiative 0000096.
