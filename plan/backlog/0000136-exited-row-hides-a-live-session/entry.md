---
title: "Backlog Entry: 0000136 - An exited row hides a live session"
summary: "If a row reads exited while its process runs with a resumed id, ccl never corrects the row and shows the session nowhere."
status: "open"
priority: "medium"
theme: "sessions"
---
# Backlog Entry: 0000136 - An exited row hides a live session

**Source feature:** none (human request)

**Source phase:** none (human request)

**Deferral source:** human request

**Date filed:** 2026-12-19

---

## Problem

A live session can vanish from `ccl list` and the TUI. It happens when its row reads `exited` and holds a session id that the human resumed inside Claude Code. Two rules combine:

1. `judge` in `src/registry/reconcile.go` follows the session file of a tty only when the row is already live. The command line still names the first session id, so the row stays `exited` for good.
2. `External` in `src/registry/external.go` skips any session id that a row holds, whatever the row's status. The session therefore doesn't show as external either.

**Evidence from 2026-12-19, with `ccl` 0.36.5:** pid 35602 ran on `ttys004` with session id `437b8f97-3fc6-4e39-a0da-b19f716aa7e2`. The row `claude-code-launcher-4` held the same tty and the same id, and it read `exited`. `ccl list` showed no live row for that process.

Entry 0000135 describes how this row became wrong. An older `ccl` that runs beside a newer one could cause the same state. Nobody has tested that case.

Feature 0000130 chose on purpose that an exited row never takes a new id (REQ-002 AC-3). That rule stops a reused tty from reviving an old row. A fix must keep it.

## Suggested Action

Return a row to `running` when a live session file names the row's own session id and its process runs on the row's tty. Both must match, so a reused tty alone changes nothing. Two rows can hold the same id, as `claude-code-launcher-3` and `claude-code-launcher-4` did, so the fix must pick one row.

As a smaller step, let only live rows hide a session from the external list.

## Why Deferred

The human asked for a backlog entry. No run was active, and a code change needs a confirmed design.
