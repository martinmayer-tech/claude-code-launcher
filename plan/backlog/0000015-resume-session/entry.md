---
title: "Backlog Entry: 0000015 - Resume a past session"
summary: "Resume a past session"
status: "open"
priority: "high"
theme: "initiative"
---
# Backlog Entry: 0000015 - Resume a past session

**Source feature:** none (human request)

**Source phase:** none (human request)

**Deferral source:** human request

**Date filed:** 2026-11-22

---

## Problem

The human wants to reopen a past conversation with Remote Control on, as `/resume` does.

## Suggested Action

Add `ccl resume {repo}`, which lists past sessions, and `ccl resume {repo} {id}`, which reopens one. Read transcripts from `~/.claude/projects/`. Take the cwd from the records, never from the folder name. Read only the head and tail of each file. Take the title from `custom-title`, then `ai-title`, then `last-prompt`. Skip unknown record types and `-p` sessions. Refuse to resume a session that is still open. Run `claude --resume {id} --name {n} --remote-control {n}`, with `--settings '{"remoteControlAtStartup":true}'` as the fallback. Treat an exit within 10 seconds as a failed resume.

## Observable condition

Fixture tests cover normal, empty, truncated, unknown-type, and large transcripts, and the parser never panics. Resuming an open session exits non-zero.

## Why Deferred

Charted as a step of initiative 0000001-initial-build, which runs each step as its own feature.
