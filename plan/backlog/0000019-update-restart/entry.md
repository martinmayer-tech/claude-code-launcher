---
title: "Backlog Entry: 0000019 - Update and restart as a launchd job"
summary: "Update and restart as a launchd job"
status: "open"
priority: "high"
theme: "initiative"
---
# Backlog Entry: 0000019 - Update and restart as a launchd job

**Source feature:** none (human request)

**Source phase:** none (human request)

**Deferral source:** human request

**Date filed:** 2026-11-22

---

## Problem

`ccl update` must close every session, upgrade Claude Code with Homebrew, and reopen them. This includes the hub, which is the caller.

## Suggested Action

Add `ccl update` and `ccl restart`. Each returns at once with a job id. The work runs as a one-shot launchd job through `launchctl bootstrap gui/{uid}` in the Aqua session. The plist uses absolute paths, sets PATH and HOME, and its log folder exists first. Find the cask with `brew list --cask` (`claude-code@latest`, then `claude-code`). Run `brew upgrade --cask {cask}` with `HOMEBREW_NO_AUTO_UPDATE=1` and a 10-minute timeout that stops the process group. Record `claude --version` before and after. Reopen every session even when the upgrade fails, and reopen the hub last. Write the update status file without secrets or Remote Control URLs.

## Observable condition

With fakes, the tests cover three upgrade outcomes: success, failure, and timeout. In every case the job reopens all sessions, and the status file holds both versions and the outcome.

## Why Deferred

Charted as a step of initiative 0000001-initial-build, which runs each step as its own feature.
