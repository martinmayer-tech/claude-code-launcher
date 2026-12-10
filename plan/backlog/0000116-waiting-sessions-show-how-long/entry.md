---
title: "Backlog Entry: 0000116 - Waiting sessions show how long"
summary: "A waiting session shows that it waits, but not for how long, so the human cannot tell which one has waited longest."
status: "open"
priority: "high"
theme: "tui"
---
# Backlog Entry: 0000116 - Waiting sessions show how long

**Source feature:** none (human request)

**Source phase:** none (human request)

**Deferral source:** human request

**Date filed:** 2026-12-10

---

## Problem

Feature 0000109 marks each waiting session and counts them. The TUI and `ccl list` do not show when a session started to wait. With several waiting sessions, the human cannot tell which one has waited longest.

## Suggested Action

- A waiting session row in the TUI shows its wait time, such as `waiting 12m`.
- `ccl list` shows the same text, and `--json` adds a `waitingSince` field.
- An external session shows its wait time too.

The check: a test session turned `waiting` 12 minutes before the test clock. Its row reads `waiting 12m`.

## Why Deferred

Filed at the human's request for initiative 0000114.
