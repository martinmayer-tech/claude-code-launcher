---
title: "Postmortem: 2026-11-28 - Unit done without RED in step 3"
summary: "A blameless record of why unit U-cli and unit U-docs reached Done with no RED or GREEN line, and how the run closed the gap."
status: "closed"
---
# Postmortem: 2026-11-28 - Unit done without RED in step 3

> Path: `plan/postmortems/2026-11-28-unit-done-without-red-in-step-3.md`. Written by `ravintio-postmortem`.

**Trigger:** Blocked stop
**Feature:** 0000051-remove-repo-search
**Date:** 2026-11-28

## Summary

Units U-cli and U-docs logged `Done:` with no `RED:` or `GREEN:` line. The `build-log-check.mjs` rule 7 flagged both at P3. The human chose late RED lines backed by real failing runs.

## Timeline

| Time | Event | Evidence |
|------|-------|----------|
| 2026-11-27T02:42:26Z | U-cli reached Done after code came before tests | build log lines `Departure: the agent wrote the doctor check` and `Done: U-cli` |
| 2026-11-28T11:04:17Z | U-docs reached Done with no test | build log line `Done: U-docs` |
| 2026-11-28T11:18:11Z | P3 closed and the check reported the rule 7 findings | build log line `Complete: P3` |
| 2026-11-28T12:54:51Z | The human chose late RED lines | build log line `Resolved: the human chose a real RED` |
| 2026-11-28T12:56:16Z | The late RED for U-cli ran against the source at `55d1b47` | commit `06b20f7` |
| 2026-11-28T12:56:16Z | A docs test failed on the docs at `5745304` and passed on the tip | `src/cli/docs_repos_removed_test.go` |

First missed chance to catch it: the `Done:` line of U-cli on 2026-11-27. No check ran at that point.

## 5 whys

1. U-cli and U-docs reached Done with no RED or GREEN line.
2. The agent wrote U-cli code first and treated U-docs as prose that needs no test.
3. Nothing ran the rule 7 check when a unit logged `Done:`.
4. `build-log-check.mjs` runs only at P3 and ship, after every P2 unit has closed.
5. The P2 flow has no per-unit gate on the RED and GREEN lines, so a miss costs rework at the end.

**Gap:** `build-log-check.mjs` rule 7 runs at P3 and ship. It does not run when a unit logs `Done:`.

## Actions

| Type | Action | Status | Owner | Lives in | Verified by | Ref |
|------|--------|--------|-------|----------|-------------|-----|
| corrective | Log late RED and GREEN lines from real runs, and add a docs test | done | step 3 | `src/cli/docs_repos_removed_test.go` | `build-log-check.mjs` reports no rule 7 finding | 06b20f7 |
| preventive | Run the rule 7 check for one unit at its `Done:` line | filed | pack maintainer | `ravintio-zero/scripts/build-log-check.mjs` | A test that logs `Done:` with no RED and expects a stop | 0000059 |
| detective | none, because the same backlog entry covers the earlier check | none | none | none | none | none |
