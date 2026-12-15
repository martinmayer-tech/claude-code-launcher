---
title: "Changelog: 0000132 - Close skips a reused tty"
summary: "ccl close no longer closes a shell window that holds the old tty of an exited session."
status: "active"
version: "1.0.0"
---

# Changelog (0000132-close-skips-a-reused-tty, 15 Dec 2026)

**Feature:** Close skips a reused tty
**Version:** set by the merge queue at merge
**PR:** pending

## What changed

- `findWindow` in `src/sessions/close.go` skips the tty match for an entry that reads `exited`. It still matches by window id when the title names the session.
- `PruneLaunchers` uses the same lookup, so it no longer treats a window that holds only the old tty as the window of an exited entry.
- The `sessions` component moves to 0.8.1.

## Why

macOS reuses tty names after a reboot. An exited entry keeps its old tty. A new shell window on that tty closed when the user ran `ccl close` on the entry.

## Deviations

- The living docs unit had no failing test, so the build log records no `RED:` line for it.

## Validation results

- The new test failed before the code change and passed after it.
- `golangci-lint run` reports 0 issues. Package coverage is 89.1%.

## Skipped phases

None.
