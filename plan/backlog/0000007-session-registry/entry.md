---
title: "Backlog Entry: 0000007 - Session registry"
summary: "Session registry"
status: "open"
priority: "high"
theme: "initiative"
---
# Backlog Entry: 0000007 - Session registry

**Source feature:** none (human request)

**Source phase:** none (human request)

**Deferral source:** human request

**Date filed:** 2026-11-22

---

## Problem

`ccl` needs a durable record of each session it opened, which survives manual window closes, Terminal crashes, and reboots.

## Suggested Action

Add a `registry` component that owns `~/Library/Application Support/ccl/sessions.json`. The folder is `0700` and the file is `0600`. Each entry holds name, repo path, session id, window id, tty, status, a hub flag, and timestamps. The file carries a schema version. Writes go to a temp file opened with `O_EXCL` and mode `0600`, then `fsync` and `rename`, under an `flock` lock. Reconcile on every command against live windows (title and tty) and `ps -t {tty}`. The statuses are `running`, `window-lost`, `exited`, and `unknown`. Other components write only through the registry API.

## Observable condition

Tests show that a crash mid-write leaves the old file intact, and that two concurrent writers never lose an entry. File modes are `0700` and `0600`.

## Why Deferred

Charted as a step of initiative 0000001-initial-build, which runs each step as its own feature.
