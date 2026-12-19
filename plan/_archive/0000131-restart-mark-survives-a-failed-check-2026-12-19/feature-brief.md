---
title: "Feature Brief - Restart mark survives a failed check"
summary: "A failed first reconcile after a boot no longer costs a session its restart mark."
status: "approved"
version: "0.1.0"
---
# Feature Brief - Restart mark survives a failed check

**Feature ID:** 0000131-restart-mark-survives-a-failed-check

## Business Goal

Terminal restores its windows after a reboot, so the first reconcile can fail to list windows. The registry then stores `unknown` and stamps `updatedAt`. The next successful check finds the session exited, but the mark `endedAtRestart` stays false. The row never shows the restart mark and `ccl restart` skips it.

## Features

| Feature | User Stories | Priority | Wave |
|---------|-------------|----------|------|
| Keep the restart mark across a failed check | As a developer, I reboot with sessions open, so that each ended session carries the restart mark even if the first check failed | must-have | 1 |

## Stack

Go, the standard library, `go test`. CI runs on GitHub Actions.

## Scope Boundaries

### In Scope

- A change to `unknown` keeps the old `updatedAt`.
- A later change from `unknown` to `exited` sets `endedAtRestart` when that time is before the boot.
- An `exited` row stays `exited` when a check fails, so an old exited row never gains the mark.

### Out of Scope

- The restart mark for a session that a check never saw live.
- The `ccl list`, TUI, and `ccl restart` displays.

### Deferred

- Nothing deferred.

## Acceptance Criteria

- [ ] A test where the first reconcile after a boot fails ends with `endedAtRestart` set on the exited row.
- [ ] A failed check on an exited row leaves the row `exited` and its mark unchanged.
- [ ] A failed check on a live row still stores `unknown`.

## Source

Backlog entry 0000127, filed 2026-12-10 from feature 0000121. The initiative chart row for step 2 pre-approves the fix: a change to `unknown` keeps the old `updatedAt`. A later change to `exited` then sets `endedAtRestart` when that time is before the boot.
