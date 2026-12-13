---
title: "Backlog Entry: 0000117 - Reopen sessions after a restart"
summary: "A reboot or crash ends every session, and ccl restore reopens them only after a planned snapshot."
status: "open"
priority: "high"
theme: "sessions"
---
# Backlog Entry: 0000117 - Reopen sessions after a restart

**Source feature:** none (human request)

**Source phase:** none (human request)

**Deferral source:** human request

**Date filed:** 2026-12-10

---

## Problem

`ccl snapshot` records the running sessions, and `ccl restore` reopens them. An unplanned restart, such as a crash or a forced reboot, takes no snapshot. After the restart, every session reads `exited`, and the registry does not mark which ones the restart ended. The human reopens each one by hand with `r`.

## Suggested Action

- The registry marks each session that was live before the last boot and has since ended.
- The TUI status line names the count of such sessions and offers `R` to reopen them.
- `ccl restore` reopens them when no snapshot job waits.
- A session ended by `ccl close` or by its own exit after the boot is never marked.

The check: a test registry holds a session that turned live before a fake boot time and one that turned live after it. After both windows close, only the first counts as ended at the restart.

## Why Deferred

Filed at the human's request for initiative 0000114.
