---
title: "Postmortem: 2026-11-28 - Destructive schema stop in step 3"
summary: "A blameless record of why step 3 of initiative 0000041 waited about 32 hours for the human to approve the repos removal."
status: "closed"
---
# Postmortem: 2026-11-28 - Destructive schema stop in step 3

> Path: `plan/postmortems/2026-11-28-destructive-schema-stop-in-step-3.md`. Written by `ravintio-postmortem`.

**Trigger:** Blocked stop
**Feature:** 0000051-remove-repo-search
**Date:** 2026-11-28

## Summary

Step 3 stopped at P2 for the human to approve the removal of the `repos` component. The chart planned the stop and named it. The run waited from 2026-11-27T02:42:37Z until the human resolved it on 2026-11-28.

## Timeline

| Time | Event | Evidence |
|------|-------|----------|
| 2026-11-27T02:36:22Z | P1 proposed the destructive change | build log line `Schema change proposed (destructive, initiative chart row 3)` |
| 2026-11-27T02:42:26Z | U-cli finished with the repos code still in place | commit `229c5a4` |
| 2026-11-27T02:42:37Z | P2 stopped for approval | build log line `Blocked: schema change proposed` |
| 2026-11-28T10:53:00Z | The human approved the proposal | build log line `Resolved: the human approved` |
| 2026-11-28T11:02:05Z | The approval landed in the proposal file | commit `d5bf435` |

First missed chance to catch it: none. The chart listed the stop in `plan/_archive/0000041-projects-and-tui-initiative-2026-11-28/initiative.md` line 27, and the stop worked as designed.

## 5 whys

1. The step waited about 32 hours with the removal unfinished.
2. The removal needs a human approval under Hard Limit 4, and the human was not at the session.
3. The step reached the stop at P2 after U-cli, and only U-remove and U-docs remained.
4. Both remaining units depend on the removal, so no unit could run beside the stop.
5. A destructive change needs a human decision by design, and a run with no human present has no way to take it.

**Gap:** none in the pack. The wait follows from Hard Limit 4, which the pack keeps on purpose.

## Actions

| Type | Action | Status | Owner | Lives in | Verified by | Ref |
|------|--------|--------|-------|----------|-------------|-----|
| corrective | Record the human approval and finish the removal | done | step 3 | `src/repos/docs/migrations/proposed-remove-repo-config.md` | Commit `5745304` deletes `src/repos/` and the tests pass | d5bf435 |
| preventive | none, because Hard Limit 4 allows no pre-approval and the chart already lists the stop | none | none | none | none | none |
| detective | none, because `resume-detect.mjs` and the `Blocked:` line already surface the stop | none | none | none | none | none |
