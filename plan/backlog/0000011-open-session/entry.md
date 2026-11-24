---
title: "Backlog Entry: 0000011 - Open a session with Remote Control"
summary: "Open a session with Remote Control"
status: "open"
priority: "high"
theme: "initiative"
---
# Backlog Entry: 0000011 - Open a session with Remote Control

**Source feature:** none (human request)

**Source phase:** none (human request)

**Deferral source:** human request

**Date filed:** 2026-11-22

---

## Problem

The human wants to start a Claude Code session in a local repo, in a visible window, with Remote Control already on.

## Suggested Action

Add a `sessions` component and `ccl open {repo} [--name {n}]`. Generate a UUID and run `claude --session-id {uuid} --name {n} --remote-control {n}` through the terminal adapter. The name defaults to the repo name, and a second session in the same repo gets a `-2` suffix. Check that the repo path exists and holds `.git`. If the folder-trust state can't be read, open the session anyway and report that it awaits trust. Record the session in the registry.

## Observable condition

With fakes, `ccl open {repo} --json` returns the name, session id, and window id. The registry holds a `running` entry, and the launcher script holds the exact `claude` argv.

## Why Deferred

Charted as a step of initiative 0000001-initial-build, which runs each step as its own feature.
