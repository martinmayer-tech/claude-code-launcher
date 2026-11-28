---
title: "Postmortem: 2026-11-28 - Destructive schema stop in step 5"
summary: "A blameless record of why step 5 of initiative 0000041 stopped at P2 for the human to approve the hub removals."
status: "closed"
---
# Postmortem: 2026-11-28 - Destructive schema stop in step 5

> Path: `plan/postmortems/2026-11-28-destructive-schema-stop-in-step-5.md`. Written by `ravintio-postmortem`.

**Trigger:** Blocked stop
**Feature:** 0000053-remove-hub
**Date:** 2026-11-28

## Summary

Step 5 stopped at the start of P2 for the human to approve three destructive proposals. They remove the `hub` component, the `hub` field of `sessions.json`, and the `hub` field of `job.json`. The stop lasted about 46 minutes.

## Timeline

| Time | Event | Evidence |
|------|-------|----------|
| 2026-11-28T13:26:42Z | P2 stopped for approval | build log line `Blocked: schema change proposed` |
| 2026-11-28T14:13:02Z | The human approved all three proposals | build log line `Resolved: the human approved` |
| 2026-11-28T14:19:07Z | The removal landed | commit `559b7b1` |

First missed chance to catch it: none. The chart listed two of the three changes and the stop. Discovery found the third change, the `job.json` field, and proposed it beside them.

## 5 whys

1. The step waited about 46 minutes with the removal unstarted.
2. Hard Limit 4 requires a human approval for each destructive change.
3. The chart named the stop, so the step wrote the proposals in P1 and stopped at P2.
4. Every code unit depends on the removal, so no unit could run beside the stop.
5. A destructive change needs a human decision by design, and the human was not in the session when the step stopped.

**Gap:** none in the pack. The wait follows from Hard Limit 4, which the pack keeps on purpose.

## Actions

| Type | Action | Status | Owner | Lives in | Verified by | Ref |
|------|--------|--------|-------|----------|-------------|-----|
| corrective | Record the human approval and finish the removal | done | step 5 | `src/hub/docs/migrations/proposed-remove-hub-component.md` | Commit `559b7b1` deletes `src/hub/` and the tests pass | 598b2b9 |
| preventive | none, because Hard Limit 4 allows no pre-approval and the chart already lists the stop | none | none | none | none | none |
| detective | none, because `resume-detect.mjs` and the `Blocked:` line already surface the stop | none | none | none | none | none |
