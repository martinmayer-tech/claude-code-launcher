---
title: "Backlog Entry: 0000106 - Show sessions ccl did not open"
summary: "A Claude Code session started outside ccl in a project folder does not show in ccl list or the TUI."
status: "open"
priority: "medium"
theme: "sessions"
---
# Backlog Entry: 0000106 - Show sessions ccl did not open

**Source feature:** none (human request)

**Source phase:** none (human request)

**Deferral source:** human request

**Date filed:** 2026-12-09

---

## Problem

On 2026-12-09, a Claude Code session ran in `~/d/claude-code-launcher`, but `ccl list` showed that project's only entry as `exited`. The registry lists only the sessions `ccl` opened. Claude Code writes one file per live session in `~/.claude/sessions/{pid}.json`, with `pid`, `sessionId`, `cwd`, and `status`. The registry already reads `sessionId` and `status` from these files for the `waiting` status (`src/registry/docs/quirks.md`).

## Suggested Action

- The TUI sessions pane and `ccl list` also show each live Claude Code session in a project folder. A session counts when its `cwd` equals the folder and no registry entry holds its id.
- These rows carry the label `external` and read `running` or `waiting`.
- `ccl` never writes these sessions to the registry, and never closes them.
- In the TUI, `enter` on an external row brings its window forward when the tty of its `pid` matches a Terminal window.
- The reader decodes only `pid`, `sessionId`, `cwd`, and `status`. It reads no other field from the file.
- The reader skips a file whose `pid` is not alive.

The check: a test folder holds three live session files. One runs in a project folder, one in another folder, and one is already in the registry. Only the first shows as `external`.

## Why Deferred

Filed at the human's request for initiative 0000102.
