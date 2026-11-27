---
title: "Backlog Entry: 0000044 - TUI to control sessions"
summary: "Adds a terminal UI that lists projects and sessions and opens, resumes, and closes them."
status: "open"
priority: "high"
theme: "tui"
---
# Backlog Entry: 0000044 - TUI to control sessions

**Source feature:** none (human request)

**Source phase:** none (human request)

**Deferral source:** human request

**Date filed:** 2026-11-27

---

## Problem

The hub runs as an empty Claude Code session in its own Terminal window, and the human finds it confusing. The human doesn't want phone control, so the hub has no remaining purpose. Local control needs a clear interface in its place.

## Suggested Action

Add a TUI that `ccl` opens with no arguments, or with `ccl tui`. It calls the same Go packages as the commands do.

The TUI does these:

- Lists the projects from entry 0000042 and the open sessions, with their status.
- Opens or resumes a session for a project.
- Closes a session.
- Runs snapshot and restore.
- Shows each project's Remote Control setting from entry 0000043.

The library, such as Bubble Tea, needs a dependency approval at chart time.

Observable conditions:

- A test drives the TUI model with key events and fakes, and the fake adapter receives the matching open and close calls.
- `ccl` with no arguments opens the TUI, and `ccl --help` still prints help.

## Why Deferred

The human proposed it on 2026-11-27, after initiative 0000031 shipped. It needs a confirmed design and a new dependency.
