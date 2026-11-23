---
title: "Postmortem: 2026-11-23 - Alias lost for a repo under a root"
summary: "A blameless record of why the scan dropped an alias name for a repo that sits under a root."
status: "closed"
---
# Postmortem: 2026-11-23 - Alias lost for a repo under a root

> Path: `plan/postmortems/2026-11-23-alias-lost-under-root.md`. Written by `ravintio-postmortem`.
> Blameless: a cause names a gap in a process, check, standard, or tool. Never name a person or an agent.

**Trigger:** P2 self-correction
**Feature:** 0000008-repo-catalogue
**Date:** 2026-11-23

## Summary

`repos.Scan` dropped an alias when its target also sat under a root, so `ccl repos lp` failed for that alias. Execution verification in P3 found it before ship. No release carried the defect.

## Timeline

| Time | Event | Evidence |
|------|-------|----------|
| 2026-11-23T01:39:16Z | Scan written with a de-duplication on path alone | commit 8fc80e3, `src/repos/scan.go` |
| 2026-11-23T01:39:16Z | The alias test used an alias with the same name as its folder | `TestReq002ScanAliasDedupesWithRoot` in commit 8fc80e3 |
| 2026-11-23T01:43:33Z | Execution verification and review of the alias path showed the alias name could vanish | build-log P3 block |
| 2026-11-23T01:43:33Z | A failing test and the fix landed | commit 036d422, build-log `Rework: REQ-002` |

First missed chance to catch it: the plan's REQ-002 acceptance criteria named no case where an alias points at a repo under a root. The plan phase could have caught it.

## 5 whys

1. The alias `lp` did not resolve when its target also sat under a root.
2. The scan dropped the second entry for the same path.
3. The de-duplication keyed on path, and the alias entry came second.
4. The test for the case used an alias equal to the folder name, so the drop looked correct.
5. The requirement listed no acceptance criterion for an alias and a root that reach one path.

**Gap:** The requirements template has no prompt to list overlaps between two data sources that feed one list.

## Actions

| Type | Action | Status | Owner | Lives in | Verified by | Ref |
|------|--------|--------|-------|----------|-------------|-----|
| corrective | Key the de-duplication on name and path, and add a test | done | step 4 | `src/repos/scan.go` | `TestReq002ScanAliasKeepsItsNameForARootRepo` | commit 036d422 |
| preventive | none, because the requirement now states the rule and the pack template change is out of scope for this step | none | none | none | none | none |
| detective | Execution verification ran the real binary against overlapping sources | done | step 4 | `plan/current/verification-report.md` | review | commit 036d422 |
