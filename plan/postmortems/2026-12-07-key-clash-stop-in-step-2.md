---
title: "Postmortem: 2026-12-07 - Key clash stop in step 2"
summary: "A blameless record of why step 2 of initiative 0000096 stopped at P0 for a key that the chart bound twice."
status: "closed"
---
# Postmortem: 2026-12-07 - Key clash stop in step 2

> Path: `plan/postmortems/2026-12-07-key-clash-stop-in-step-2.md`. Written by `ravintio-postmortem`.

**Trigger:** Blocked stop
**Feature:** 0000100-copy-and-paste-in-the-tui
**Date:** 2026-12-07

## Summary

The chart bound `c` to copy in step 2, and `c` already closes a session. The step stopped at P0 and waited about 4 hours 40 minutes until the human chose copy on select.

## Timeline

| Time | Event | Evidence |
|------|-------|----------|
| 2026-12-07 | The chart approved step 2 with `c` as the copy key | `plan/_archive/0000096-ccl-sessions-and-clipboard-initiative-2026-12-07/initiative.md` at commit `13975b4` |
| 14:01 | P0 found that `keys.Close` binds `c` and stopped | `Blocked:` line in `plan/current/build-log.md`, commit `c4e8fd4` |
| 18:41 | The human chose copy on select and the chart rows changed | `Resolved:` line in `plan/current/build-log.md`, commit `a8d5128` |

First missed chance to catch it: I-A Chart. The clarity check on backlog entry 0000098 had no step that compares a new key with `src/tui/keys.go`.

## 5 whys

1. Step 2 stopped at P0 for about 4 hours 40 minutes.
2. The chart bound `c` to copy while `c` already closes a session.
3. Nothing in Chart compared the key in the backlog entry with the keymap of the product.
4. The Chart clarity check tests the entry text for a problem, an outcome, and an observable condition, and never reads source.
5. The roadmap standards give Chart no check for a name that a step adds, such as a key, a flag, or a command.

**Gap:** Chart has no check that a key or flag a step adds is free in the product.

## Actions

| Type | Action | Status | Owner | Lives in | Verified by | Ref |
|------|--------|--------|-------|----------|-------------|-----|
| corrective | Replace the copy key with copy on select in the step 2 rows | done | coordinator | `plan/_archive/0000096-ccl-sessions-and-clipboard-initiative-2026-12-07/initiative.md` | `TestReq002CKeepsClosingASession` | a8d5128 |
| preventive | Add a Chart check that greps the product for each key, flag, or command that an entry adds | filed | pack maintainer | `ravintio-zero/standards/roadmap-standards.md` in the pack repo | a chart test with an entry that adds a bound key | pack repo backlog entry 0000853 |
| detective | none, because P0 found the clash before any code and stopped with a `Blocked:` line | none | none | none | none | none |
