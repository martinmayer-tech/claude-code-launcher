---
title: "Backlog Entry: 0000040 - Hub supervisor stops after failed starts"
summary: "The hub supervisor retries a failing hub start forever and leaves a window open after each failure."
status: "open"
priority: "high"
theme: "initiative"
---
# Backlog Entry: 0000040 - Hub supervisor stops after failed starts

**Source feature:** none (human request)

**Source phase:** none (human request)

**Deferral source:** human request

**Date filed:** 2026-11-26

---

## Problem

On 2026-11-26 the MacBook filled with Terminal windows. Each window showed `zsh: no such file or directory` for a launcher script.

- The launchd job `com.ccl.hub-supervisor` runs `ccl hub ensure` every 60 seconds.
- The installed binary still had the separator bug that step 1 of initiative 0000031 fixed. Each hub start opened a window, then failed to parse the reply from Terminal.
- `~/Library/Application Support/ccl/logs/hub-supervisor.log` holds 237 lines that read `open: unexpected osascript output`.

The supervisor has two faults that turn one failure into a stream of windows.

- `src/hub/supervisor.go` allows 3 starts in any 10 minutes. After 10 minutes it tries again. A hub that can never start opens about 18 windows an hour without end.
- A start that opens a window and then fails leaves that window open. Nothing closes it.

The agent stopped the job with `launchctl bootout gui/{uid}/com.ccl.hub-supervisor`.

## Suggested Action

- After 3 starts inside the backoff window with no hub running, write a stopped state to `hub-health.json`. Open nothing while that state holds.
- Clear the stopped state when the human runs `ccl hub start`.
- When a start opens a window and then fails, close that window before the start returns its error.
- Show the stopped state where `ccl` already reports hub health, with the fix `ccl hub start`.

## Observable condition

With a fake hub that never starts and an injected clock, `ccl hub ensure` opens at most 3 windows over 2 hours. A failed start closes the window it opened.

## Why Deferred

Found on the MacBook after step 1 of initiative 0000031 merged. Initiative 0000031 picks it up as step 4.
