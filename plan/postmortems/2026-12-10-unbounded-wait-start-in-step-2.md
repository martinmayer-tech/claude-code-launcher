---
title: "Postmortem: 2026-12-10 - unbounded wait start in step 2"
summary: "A blameless record of why a time with no upper bound passed the implement phase."
status: "closed"
---
# Postmortem: 2026-12-10 - unbounded wait start in step 2

**Trigger:** P2 self-correction
**Feature:** 0000120-waiting-sessions-show-how-long
**Date:** 2026-12-10

## Summary

The registry accepted any positive `statusUpdatedAt`. A time past the year 9999 would have made `ccl list --json` fail. The run fixed it before ship.

## Timeline

| Time | Event | Evidence |
|------|-------|----------|
| 2026-12-10T13:50:00Z | The requirement allowed any positive whole number | `req-001-external-wait-start.md`, commit "Add the requirements" |
| 2026-12-10T13:51:00Z | REQ-001 went green with no upper bound | Build log `GREEN: REQ-001` |
| 2026-12-10T13:59:00Z | The security review found the gap, and a test reproduced it | Build log `Rework: REQ-001` |

First missed chance to catch it: the Input Validation section of the requirement.

## 5 whys

1. A huge time passed the registry.
2. The code checked only that the value was above zero.
3. The test cases covered only the values that the requirement named.
4. The requirement named no upper bound.
5. The requirement template asks for characters and length, and not for a numeric range.

**Gap:** the requirement template has no range line for a numeric input.

## Actions

| Type | Action | Status | Owner | Lives in | Verified by | Ref |
|------|--------|--------|-------|----------|-------------|-----|
| corrective | Drop a time past the year 9999 | done | registry | `src/registry/external.go` | `TestReq001ExternalStatusUpdatedAt` | f1224e7 |
| preventive | Ask for both bounds of a numeric input in the requirement template | filed | pack | `~/d/ravintio/zero` | the template line | 0000874 |
| detective | none, because the P3 security review already found this class of gap | none | pack | none | none | none |
