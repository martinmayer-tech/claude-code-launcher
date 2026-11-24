---
title: "Backlog Entry: 0000013 - List and close sessions"
summary: "List and close sessions"
status: "open"
priority: "high"
theme: "initiative"
---
# Backlog Entry: 0000013 - List and close sessions

**Source feature:** none (human request)

**Source phase:** none (human request)

**Deferral source:** human request

**Date filed:** 2026-11-22

---

## Problem

The human needs to see the open sessions and close one or all of them without losing work.

## Suggested Action

Add `ccl list [--json]`, `ccl close {name}`, and `ccl close --all`. `close` accepts a registry name only. Before it types anything, it checks that the tab's tty runs `claude` with the expected session id. It types `/exit` with `do script`, sends `SIGTERM` after 15 seconds, and waits until no `claude` process remains. Then it closes the window and marks the entry `exited`, keeping the session id for resume. `--all` skips the hub entry. The close path is a state machine with an injected clock, so tests use no real timers.

## Observable condition

Timeline tests cover three cases: `/exit` succeeds, the session needs `SIGTERM`, and the wrong process sits on the tty, which refuses. `close --all` leaves the hub open.

## Why Deferred

Charted as a step of initiative 0000001-initial-build, which runs each step as its own feature.
