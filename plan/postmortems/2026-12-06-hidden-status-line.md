---
title: "Postmortem: 2026-12-06 - An open prompt hid the status line"
summary: "A design named a status line that the screen hides in that state, so REQ-003 needed a second attempt."
status: "closed"
---
# Postmortem: 2026-12-06 - An open prompt hid the status line

**Trigger:** P2 self-correction
**Feature:** 0000090-project-names-from-path
**Date:** 2026-12-06

## Summary

The first GREEN attempt on REQ-003 stayed RED. The run needed a change to `src/tui/view.go`, which neither the plan nor the implementer brief listed.

## Timeline

| Time | Event | Evidence |
|------|-------|----------|
| 2026-12-06T02:23:21Z | The design says the status line shows the error while the name prompt is open | commit 8f13e5e |
| 2026-12-06T02:24:20Z | The plan lists no read of `src/tui/view.go` | commit 779dd23 |
| 2026-12-06T02:28:59Z | The second attempt shows the error above the open prompt | commit b6977d3, build-log `Note: u3b` line |

First missed chance to catch it: the P1 branch-point reread, which listed no view file for a requirement that names a message.

## 5 whys

1. The REQ-003 error test failed after the first change.
2. The view draws an open prompt in place of the status line.
3. The design named the status line without a read of the view code.
4. The plan listed only the files that the units expected to edit.
5. No plan step reads the code that draws a message that a requirement names.

**Gap:** the plan phase does not check that a named UI message can show in the named state.

## Actions

| Type | Action | Status | Owner | Lives in | Verified by | Ref |
|------|--------|--------|-------|----------|-------------|-----|
| corrective | Show the error on a line above the open prompt | done | `tui` component | `src/tui/view.go` | `TestReq003NamePromptTakesTheBackendDefaultName` | b6977d3 |
| preventive | Make the plan phase read the code that draws a named UI message | filed | RAVINTIO Zero | plan skill | review at pickup | 0000796 |
| detective | none, because the REQ-003 test found the failure in P2 | none | none | none | none | none |

The preventive entry is in the backlog of the RAVINTIO Zero repo. It has no commit yet.
