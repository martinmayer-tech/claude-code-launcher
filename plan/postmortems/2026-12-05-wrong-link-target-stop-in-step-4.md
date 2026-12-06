---
title: "Postmortem: 2026-12-05 - Wrong link target stop in step 4"
summary: "A blameless record of why step 4 of initiative 0000089 stopped at P0 on a pre-approved link target."
status: "closed"
---
# Postmortem: 2026-12-05 - Wrong link target stop in step 4

> Path: `plan/postmortems/2026-12-05-wrong-link-target-stop-in-step-4.md`. Written by `ravintio-postmortem`.

**Trigger:** Blocked stop
**Feature:** 0000093-fix-the-stale-initiative-link
**Date:** 2026-12-05

## Summary

Step 4 stopped at P0 because the pre-approved link target did not hold the cited schema row. The stop lasted about 17 minutes, until the human approved a corrected target.

## Timeline

| Time | Event | Evidence |
|------|-------|----------|
| 2026-12-04T04:53:52Z | The chart pre-approved the 0000076 archive as the link target | commit `6c2e948`, `## Decisions` row for step 4 |
| 2026-12-05T01:46:37Z | P0 stopped because the schema row is in the 0000063 archive | build log line `Blocked: the pre-approved link target is wrong` |
| 2026-12-05T02:04:01Z | The human approved the 0000063 archive | build log line `Resolved: the human approved the corrected target`, commit `e595109` |

First missed chance to catch it: I-A Chart wrote the `## Decisions` row. A read of the target file at that point shows no `registry` row.

## 5 whys

1. Step 4 stopped at P0 and waited for the human.
2. The pre-approved target held no `registry` schema row, and no other row allowed a different target.
3. The chart and entry 0000088 both named the 0000076 archive as the delivery that moved the cited chart.
4. Nothing compared the cited content with the file at the named path before the human confirmed the chart.
5. I-A Chart has no rule that checks a file path in a pre-approved answer.

**Gap:** I-A Chart does not check that a pre-approved target holds the content that the answer assumes.

## Actions

| Type | Action | Status | Owner | Lives in | Verified by | Ref |
|------|--------|--------|-------|----------|-------------|-----|
| corrective | Record the approved target for step 4 | done | step 4 | `plan/_archive/0000093-fix-the-stale-initiative-link-2026-12-06/build-log.md` | the `Resolved:` line | e595109 |
| preventive | Add a chart check for file paths in pre-approved answers | filed | pack maintainer | `ravintio-zero/standards/roadmap-standards.md` in the pack repo | review of the pack change | 0000794 |
| detective | none, because the P0 link target check found the error before any edit | none | none | none | none | none |
