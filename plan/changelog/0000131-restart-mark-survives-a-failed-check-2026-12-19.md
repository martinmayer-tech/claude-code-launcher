---
title: "Changelog: 0000131 - Restart mark survives a failed check"
summary: "A failed first check after a boot no longer costs a session its restart mark."
status: "active"
version: "1.0.0"
---

# Changelog (0000131-restart-mark-survives-a-failed-check, 19 Dec 2026)

**Feature:** Restart mark survives a failed check
**Version:** set by the merge queue at merge
**PR:** pending

## What changed

- `Reconcile` in `src/registry/reconcile.go` keeps `updatedAt` when it changes an entry to `unknown`.
- A later change from `unknown` to `exited` sets `endedAtRestart` when `updatedAt` is before the boot.
- A failed check leaves an `exited` entry as it is, so an old exited row never gains the mark.
- The `registry` component moves to 0.6.2.

## Why

Terminal restores its windows after a reboot, so the first check can fail. The row then read `unknown` with a fresh `updatedAt`. The next check found it exited and set no mark, so `ccl restart` skipped it.

## Deviations

- The chart row names only the `updatedAt` rule. The guard for an `exited` row is an addition. Without it, a failed check on an old exited row would let a later good check set the mark. The row exited before the boot.
- An existing test expected no mark for an `unknown` row that exits. The test now expects the mark, as the chart row requires.

## Validation results

- The new tests failed before the code change and passed after it.
- `golangci-lint run` reports 0 issues. Total coverage is 92.2%.

## Skipped phases

None.
