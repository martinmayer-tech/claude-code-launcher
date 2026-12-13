---
title: "Postmortem: 2026-12-10 - Stamp line merge stop in step 1"
summary: "A blameless record of why a step stopped on merge conflicts in header lines, and the actions that close the gap."
status: "closed"
---
# Postmortem: 2026-12-10 - Stamp line merge stop in step 1

**Trigger:** Blocked stop
**Feature:** 0000119-project-rows-show-the-git-branch
**Date:** 2026-12-10

## Summary

PR #92 conflicted with the initiative branch after step 5 merged. The step stopped, although each conflict held header lines only.

## Timeline

| Time | Event | Evidence |
|------|-------|----------|
| 2026-12-10T13:10:37Z | Step 5 merged into the initiative branch | `## Merges` table in `plan/_archive/0000114-ccl-knows-where-work-stands-initiative-2026-12-13/initiative.md` |
| 2026-12-10T13:15:12Z | The step stopped on conflicts in three files that `shared-files.mjs` does not resolve | `Blocked:` line in the build log, commit `d92c255` |
| 2026-12-10T13:18:34Z | The initiative branch merged into the step branch | commit `b4a90fe` |
| 2026-12-10T13:18:44Z | The stop cleared | `Resolved:` line in the build log, commit `95ed8d3` |

First missed chance to catch it: Chart. Steps in different lanes both write header lines, and no `## Decisions` row covered that conflict.

## 5 whys

1. The step stopped with a conflicting PR.
2. The step branch and the initiative branch changed the same header lines.
3. Each step writes `Last updated` and manifest stamp lines, and steps in different lanes run at once.
4. The step had no rule that let it resolve those lines.
5. `shared-files.mjs` covers no component manifest, component registry, or dependency graph.

**Gap:** `shared-files.mjs` does not resolve header lines that every step writes.

## Actions

| Type | Action | Status | Owner | Lives in | Verified by | Ref |
|------|--------|--------|-------|----------|-------------|-----|
| corrective | Merge the initiative branch and keep this step's stamp lines | done | coordinator | `src/cli/component.yml` | `go test ./...` | b4a90fe |
| preventive | Resolve header lines of living docs and manifests in `shared-files.mjs` | filed | pack maintainer | `ravintio-zero/scripts/shared-files.mjs` in the pack repo | pack tests | 0000872 |
| detective | none, because the `mergeable` check found the conflict before the CI wait | none | none | none | none | none |
