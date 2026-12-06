---
title: "Postmortem: 2026-12-06 - Stale backlog index stop in step 3"
summary: "A blameless record of why a merge of another step failed CI on the closing push of step 3."
status: "closed"
---
# Postmortem: 2026-12-06 - Stale backlog index stop in step 3

> Path: `plan/postmortems/2026-12-06-stale-backlog-index-stop-in-step-3.md`. Written by `ravintio-postmortem`.

**Trigger:** Blocked stop
**Feature:** 0000092-script-renders-the-tui-images
**Date:** 2026-12-06

## Summary

CI failed on the closing push of PR 71 because the merged backlog index was stale. The step stopped for about 39 minutes, until the human approved a base merge.

## Timeline

| Time | Event | Evidence |
|------|-------|----------|
| 2026-12-06T02:32:14Z | Step 4 merged into the initiative branch | `## Merges` table in `plan/_archive/0000089-ccl-backlog-sweep-initiative-2026-12-06/initiative.md` |
| 2026-12-06T02:36:29Z | CI started on the closing push, commit `b3ae6f3` | CI run 47599097203 |
| 2026-12-06T02:36:34Z | `validate-branch` reported a stale `plan/backlog/index.md` | CI run 47599097203, step `Check the backlog index` |
| 2026-12-06T02:37:30Z | The step stopped | build log line `Blocked: CI failed on PR #71` |
| 2026-12-06T03:16:10Z | The human approved the fix, and the coordinator merged the initiative branch | build log line `Resolved:`, commit `2917b75` |

First missed chance to catch it: the push of `b3ae6f3`. Step 4 had merged by then, and no instruction told the step to merge the base first.

## 5 whys

1. CI failed on the closing push of PR 71.
2. The merge of the PR head and the base held a stale `plan/backlog/index.md`.
3. Step 3 and step 4 each deleted a backlog entry, and git combined both index copies with no conflict.
4. Only the merge queue rebuilds the index after a base merge, and the step had not reached the queue.
5. I-D Advance allows no push after a failed closing run, even when only a shared file causes the failure.

**Gap:** I-D Advance has no fix for a closing push failure that a shared file causes.

## Actions

| Type | Action | Status | Owner | Lives in | Verified by | Ref |
|------|--------|--------|-------|----------|-------------|-----|
| corrective | Merge the initiative branch and rebuild the backlog index | done | coordinator | `plan/backlog/index.md` | `validate-branch` passes on PR 71 | 2917b75 |
| preventive | Give I-D Advance a fix for a failure that only a shared file causes | filed | pack maintainer | `ravintio-zero/standards/roadmap-standards.md` in the pack repo | a test with two steps that each delete an entry | 0000797 |
| detective | none, because the `Check the backlog index` job found the stale file on the first run that held it | none | none | none | none | none |
