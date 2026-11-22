---
title: "Backlog Entry: 0000005 - Terminal adapter"
summary: "Terminal adapter"
status: "open"
priority: "high"
theme: "initiative"
---
# Backlog Entry: 0000005 - Terminal adapter

**Source feature:** none (human request)

**Source phase:** none (human request)

**Deferral source:** human request

**Date filed:** 2026-11-22

---

## Problem

`ccl` must open and close visible Terminal.app windows. Building AppleScript from user text would allow injection.

## Suggested Action

Add a `terminal` component behind a Go interface, with a fake for tests. Use one fixed AppleScript file per operation, called as `/usr/bin/osascript {file} {args...}` through `exec.Command`. Values arrive only through `on run argv`. Opening writes a `0700` launcher script that runs `exec claude ...`, and Terminal runs only that path. Set the window title to `ccl:{name}:{uuid}`, and return the window id and tab tty. Close a window with `saving no`. Give every call a timeout, and map error -1743 to a permission error. One contract test suite runs against the fake always, and against real Terminal only when `CCL_E2E=1`.

## Observable condition

The contract suite passes against the fake in CI. A repo name holding quotes, spaces, `$()`, and backticks reaches the launcher script as one argument and never enters AppleScript source.

## Why Deferred

Charted as a step of initiative 0000001-initial-build, which runs each step as its own feature.
