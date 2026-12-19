---
title: "Retrospective: 2026-12-19 - ccl sessions stay accurate"
summary: "A blameless review of initiative 0000129, its five steps, its queue stops, and the one fix they need."
status: "open"
---
# Retrospective: 2026-12-19 - ccl sessions stay accurate

**Mode:** initiative
**Subject:** 0000129-ccl-sessions-stay-accurate
**Date:** 2026-12-19

## Summary

All five steps shipped, as versions 0.36.1 to 0.36.5, with the patch bumps the chart planned. Every step passed CI on its first push. The merge queue then stopped on header lines in two docs, and the run waited four days for a human answer.

## What helped

- The chart named the exact fix for steps 1, 2, and 3, so no step met an open fork (`plan/retrospectives/0000131-restart-mark-survives-a-failed-check-2026-12-19.md`).
- The chart told step 4 to check first whether a wide name can reach the row. None can, so the step shipped no code (`plan/retrospectives/0000133-wide-project-names-fit-the-row-2026-12-15.md`).
- Step 5 gave its new workflow a pull request trigger on its own path. The workflow ran before it merged (run 49456024987, 69 seconds).

## What slowed the work

- The merge queue stopped on `docs/component-registry.md` and `docs/dependency-graph.md`. Each conflict held only a `Last updated` line. It stopped PR #104 once and PR #105 twice (`plan/.initiative-logs/step-1.log`, `plan/.initiative-logs/step-5.log`).
- A chart decision already gave the answer for those lines. The queue does not read chart decisions, so the run waited from 2026-12-15 03:53 to 2026-12-19 11:48.

## Initiative questions

1. Charted versus shipped (steps, bumps, versions): all five steps shipped with the charted patch bump. Merge order was step 4, step 3, step 1, step 2, and step 5. The run added no coordinator PR between activation and delivery.
2. Friction that repeated across steps:
   - `Last updated` conflicts stopped the queue three times.
   - The prose check rejected build log lines in steps 2, 3, 4, and 5. Long `Decision` lines caused it in steps 2, 3, and 4.
   - `gate-write` refused a file in steps 1, 2, and 5, because a design path or the run marker was missing when the command started.
3. Each stop and how long each step took:

   | Step | PR raised | Merged | Stops |
   |------|-----------|--------|-------|
   | 4 | 2026-12-15 03:23 | 2026-12-15 03:43 | none |
   | 3 | 2026-12-15 03:25 | 2026-12-15 03:48 | none |
   | 1 | 2026-12-15 03:27 | 2026-12-19 11:56 | One queue stop. A merge of the initiative branch cleared it (`81de4ea`). |
   | 2 | 2026-12-19 12:01 | 2026-12-19 12:12 | none. It waited for step 1. |
   | 5 | 2026-12-15 03:33 | 2026-12-19 12:19 | Two queue stops. Two merges cleared them (`01bb946`, `5206838`). |

   Activation merged at 2026-12-15 03:19.
4. Initiative tooling gaps:
   - The queue's shared file list lacks the two living docs (zero 0000872).
   - The `## Merges` table records a time before the merge. It shows 03:30 for step 4, and GitHub shows 03:43 (zero 0000917).
   - Step 1 logged `Complete: P4` at 03:27:13, before PR #104 existed at 03:27:35. No entry covers this.

## Keep

- Ask P0 to prove that a fault can happen before any plan work (`plan/retrospectives/0000133-wide-project-names-fit-the-row-2026-12-15.md`).
- Name the exact fix in the chart when the backlog entry already holds it (`## Decisions` in the archived chart).

## Change

- Let the merge queue resolve the `Last updated` line of every living doc (`plan/.initiative-logs/step-5.log`).
- Observe a criterion that needs a live ccl window before the initiative closes. Step 1 recorded its brief criterion as `not-verifiable`, because the run had no such window (`plan/_archive/0000130-resumed-sessions-show-once-2026-12-15/verification-report.md`).

## Actions

| Change | Owner | Lives in | Verified by | Filed as |
|--------|-------|----------|-------------|----------|
| Add the two living docs to the queue's shared file list | pack | `ravintio-zero/scripts/shared-files.mjs` | A queue test with a `Last updated` conflict | zero `plan/backlog/0000872-shared-files-misses-step-conflicts`, from initiative 0000114 |
| Check the resume fix in a real ccl window | human | an installed `ccl` at 0.36.5 | `ccl list` shows one row after a resume inside Claude Code | none: the delivery PR body asks for this check |
