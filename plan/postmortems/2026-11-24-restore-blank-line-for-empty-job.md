---
title: "Postmortem: 2026-11-24 - Restore printed a blank line for an empty job"
summary: "A blameless record of why ccl restore printed a leading blank line for a job with no sessions."
status: "closed"
---
# Postmortem: 2026-11-24 - Restore printed a blank line for an empty job

> Path: `plan/postmortems/2026-11-24-restore-blank-line-for-empty-job.md`. Written by `ravintio-postmortem`.
> Blameless: a cause names a gap in a process, check, standard, or tool. Never name a person or an agent.
> Copy no credential from a log. Name the file and the line instead.

**Trigger:** P2 self-correction
**Feature:** 0000016-snapshot-restore
**Date:** 2026-11-24

## Summary

`ccl restore` printed a blank first line when the job held no session. Execution verification in P3 found it before ship. No release carried the defect.

## Timeline

| Time | Event | Evidence |
|------|-------|----------|
| 2026-11-24T01:55:00Z | The restore text joined the session lines and a status line with a newline, so an empty list left a blank line | `src/cli/restore.go`, commit "Add ccl snapshot and ccl restore" |
| 2026-11-24T01:55:00Z | The restore tests used jobs with sessions only | `src/cli/restore_test.go` |
| 2026-11-24T01:56:40Z | Execution verification ran `ccl restore` on a job with no sessions and saw the blank line | build-log P3 block |
| 2026-11-24T01:56:55Z | A failing test and the fix landed | commit 0933add, build-log `Rework: REQ-003` |

First missed chance to catch it: the plan's REQ-003 acceptance criteria named no case with an empty session list. The plan phase could have caught it.

## 5 whys

1. The output of `ccl restore` began with a blank line.
2. The text builder joined an empty session list to the status line with a newline.
3. No test ran the command on a job with no sessions.
4. The requirement listed an empty snapshot as a scenario in the brief, but no acceptance criterion pinned the restore output for it.
5. The requirement template has no prompt to check each output builder against an empty input.

**Gap:** The requirements template has no prompt to list the empty-input case for each command output.

## Actions

| Type | Action | Status | Owner | Lives in | Verified by | Ref |
|------|--------|--------|-------|----------|-------------|-----|
| corrective | Build the text without the blank line, and add a test for the empty job | done | step 8 | `src/cli/restore.go` | `TestReq003RestoreOfAnEmptyJobPrintsNoBlankLine` | commit 0933add |
| preventive | none, because the pack template change is out of scope for this step | none | none | none | none | none |
| detective | Execution verification ran the real binary on an empty job | done | step 8 | `plan/current/verification-report.md` | review | commit 0933add |
