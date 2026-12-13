---
title: "Postmortem: 2026-12-13 - govulncheck CI stop in step 3"
summary: "A blameless record of why PR 96 failed the govulncheck gate, and the actions that close the gap."
status: "closed"
---
# Postmortem: 2026-12-13 - govulncheck CI stop in step 3

> Path: `plan/postmortems/2026-12-13-govulncheck-ci-stop-in-step-3.md`. Written by `ravintio-postmortem`.
> Blameless: a cause names a gap in a process, check, standard, or tool. Never name a person or an agent.
> Copy no credential from a log. Name the file and the line instead.

**Trigger:** Blocked stop
**Feature:** 0000121
**Date:** 2026-12-13

## Summary

The `gates` job on PR 96 failed at `govulncheck` on GO-2026-7038. The `go` line in `go.mod` allowed go1.27.4. The step stopped until the initiative branch pinned Go 1.27.5.

## Timeline

| Time | Event | Evidence |
|------|-------|----------|
| 2026-12-10T22:51:10Z | P3 notes that `govulncheck` fails locally on GO-2026-7038, inherited from the base. | `plan/current/build-log.md`, P3 block |
| 2026-12-10T22:53:31Z | PR 96 raised. The `gates` job fails at `govulncheck`. | `plan/current/build-log.md`, P4 block |
| 2026-12-10T22:53:31Z | The step writes `Blocked:` because `Step CI fixes` reads `stop` and step 3 does not own `go.mod`. | `plan/current/build-log.md` |
| 2026-12-13 | The initiative branch requires Go 1.27.5. | commit `fc5866f`, PR 98 |
| 2026-12-13 | The step merges the initiative branch and logs `Resolved:`. | commits `e263984`, `9787eca` |

First missed chance to catch it: the initiative chart at activation. A `govulncheck` run on the base would have shown the failure before step 1.

## 5 whys

1. PR 96 failed the `govulncheck` gate.
2. The toolchain in `go.mod` was go1.27.4, which holds GO-2026-7038.
3. Go published the advisory after the base branch last passed CI.
4. No check ran `govulncheck` on the initiative base before the steps began.
5. The initiative process has no baseline run of the CI gates against the initiative branch itself.

**Gap:** the initiative activation stage does not run the CI gates on the initiative branch, so an inherited failure surfaces in each step PR.

## Actions

| Type | Action | Status | Owner | Lives in | Verified by | Ref |
|------|--------|--------|-------|----------|-------------|-----|
| corrective | Pin Go 1.27.5 in `go.mod` and merge it into the step branch. | done | step 3 | `go.mod` | CI `gates` job | `fc5866f`, `e263984` |
| preventive | none, because the initiative branch now holds the pin and later steps inherit it. | none | none | none | none | none |
| detective | none, because P3 already detected the failure and logged it before ship. | none | none | none | none | none |
