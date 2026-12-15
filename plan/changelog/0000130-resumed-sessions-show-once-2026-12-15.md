---
title: "Changelog: 0000130 - Resumed sessions show once"
summary: "A session that the human resumes inside a ccl window shows as one row with the current session id."
status: "active"
version: "1.0.0"
---

# Changelog (0000130-resumed-sessions-show-once, 15 Dec 2026)

**Feature:** Resumed sessions show once
**Version:** set by the merge queue at merge
**PR:** pending

## What changed

- `External` hides a session file when its process runs claude on the tty of a live entry.
- `Reconcile` stores the session id from that file in the entry and keeps the entry live.
- The new `PIDProber` reads the tty and command line of one pid with `ps`.

## Why

A resume inside a ccl window keeps the command line and writes a new session id to the session file. The list then showed two running rows for one process.

## Deviations

- Two `cli` tests read the real `~/.claude/sessions` folder through the default source. The run closed that source in those tests, so `design.md` and the execution plan now list `src/cli/`.
- The merge queue sets the product version, so the run left `product.yml` and `docs/about.md` alone.

## Validation results

- Each new test failed before its code change and passed after it.

## Skipped phases

None.
