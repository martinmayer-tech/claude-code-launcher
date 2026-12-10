---
title: "Backlog Entry: 0000125 - Close can hit a reused tty"
summary: "Closing an exited session after a reboot can close an unrelated shell window on the same tty."
status: "open"
priority: "medium"
theme: "sessions"
---
# Backlog Entry: 0000125 - Close can hit a reused tty

**Source feature:** 0000121-reopen-sessions-after-a-restart

**Source phase:** P2

**Deferral source:** discovered mid-flight

**Date filed:** 2026-12-10

---

## Problem

macOS reuses tty names after a reboot. `Closer.Close` in `src/sessions/close.go` finds the window of an entry by its tty first. An exited entry keeps its old tty. If a new window with only a shell holds that tty, `ccl close {name}` closes it.

## Suggested Action

For an entry that reads `exited`, skip the window lookup by tty.

## Why Deferred

`src/sessions/` is outside the paths of step 3, and the behaviour predates it.
