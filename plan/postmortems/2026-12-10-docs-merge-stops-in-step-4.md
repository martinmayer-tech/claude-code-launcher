---
title: "Postmortem: 2026-12-10 - Docs merge stops in step 4"
summary: "A blameless record of why a step stopped twice on merge conflicts in docs, and the actions that close the gap."
status: "closed"
---
# Postmortem: 2026-12-10 - Docs merge stops in step 4

**Trigger:** Blocked stop
**Feature:** 0000122-project-groups
**Date:** 2026-12-10

## Summary

PR #91 conflicted with the initiative branch, and the step stopped twice. The first stop needed a new chart decision, and the second needed a hand merge.

## Timeline

| Time | Event | Evidence |
|------|-------|----------|
| 2026-12-10T13:17:44Z | The step stopped on a conflicting PR | `Blocked:` line in the build log, commit `79bfe6c` |
| 2026-12-10T13:22:03Z | A chart decision for stamp lines cleared the first stop | commit `dfaf933`, commit `2ac518d` |
| 2026-12-10T13:22:38Z | The step stopped again on a coverage figure that the decision did not list | commit `5f184c9` |
| 2026-12-10T13:39:24Z | The initiative branch merged into the step branch, and the ADR took a new number | commit `0fab6c5`, commit `a1468f5` |

First missed chance to catch it: Chart. Steps in different lanes add to the same docs, and no `## Decisions` row covered those conflicts.

## 5 whys

1. The step stopped with a conflicting PR.
2. The step branch and the initiative branch added content to the same docs.
3. Steps in different lanes run at once, and each one updates the living docs.
4. The step had no rule that let it keep both sides.
5. `shared-files.mjs` resolves only a short list of files, and Chart adds no standard rows for the others.

**Gap:** no standard rule covers a docs conflict outside the shared files.

## Actions

| Type | Action | Status | Owner | Lives in | Verified by | Ref |
|------|--------|--------|-------|----------|-------------|-----|
| corrective | Merge the initiative branch, keep both sides, and renumber the ADR | done | coordinator | `docs/` | `go test ./...` | 0fab6c5 |
| preventive | Add chart decisions for stamp lines and for docs conflicts | done | coordinator | `plan/_archive/0000114-ccl-knows-where-work-stands-initiative-2026-12-13/initiative.md` | the next step that merges | 4f91d35 |
| detective | none, because the `mergeable` check found each conflict before the CI wait | none | none | none | none | none |
