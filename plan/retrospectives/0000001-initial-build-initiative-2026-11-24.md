---
title: "Retrospective: 2026-11-24 - Initial build initiative"
summary: "A blameless review of initiative 0000001, which built ccl in 12 steps, and the changes it files."
status: "open"
---
# Retrospective: 2026-11-24 - Initial build initiative

**Mode:** initiative
**Subject:** 0000001-initial-build
**Date:** 2026-11-24

## Summary

All 12 charted steps shipped as v0.1.0 to v0.12.0, with no step dropped or added. The steps themselves ran cleanly. Most lost time came from merge conflicts between parallel steps and from one planned human stop.

## What helped

- Every step ran P0 to P4 with no `Blocked:` line in its own build log. Only steps 4 and 8 logged a `Rework:` line.
- The Go gates caught a duplicate `resolveRepo` declaration at a merge, before CI (`0000008` merge commit `e372659`).
- Two P2 self-corrections each got a postmortem (`plan/postmortems/2026-11-23-alias-lost-under-root.md`, `plan/postmortems/2026-11-24-restore-blank-line-for-empty-job.md`).
- Lanes let steps 2, 3, and 4 run at once, and later steps 6 and 10. The `## Merges` table shows the merge times.

## What slowed the work

- The merge queue stopped three times on parallel steps. Each stop came from shared living docs and a reused ADR id (step 4 PR #6, step 10 PR #9 twice). Pack entry 0000598 records it.
- Step 12 stopped on a `## Decisions` row that waited for a human test at the MacBook. The human was away, and the run sat idle from 04:19 to 09:20 UTC. The product could detect the same fact at runtime through `ccl doctor`, so the run never needed the stop.
- A restarted step kept its stale worktree and stopped a second time (driver output 2026-11-24T09:20Z). Pack entry 0000599 records it.
- Each P3 ran the pack's shell suite twice in clean clones. That took 20 to 40 minutes per step, as the step 1, 2, and 7 retrospectives record.
- Step 1's wait loop matched its own shell, so the human ran step 1's gates by hand (pack entry 0000599).

## Initiative questions

1. Charted versus shipped: all 12 steps shipped with a `minor` bump, as charted. Versions follow merge order, so step 3 is v0.2.0 and step 2 is v0.3.0, and steps 8 and 10 swapped too. Chart scope held, apart from one row change for step 12 (PR #13).
2. Friction that repeated across steps:
   - Living-doc conflicts and ADR id clashes at the base merge.
   - Prose-check failures at commit time, recorded in the step 3, 11, and 12 retrospectives.
   - Long pack-suite runs in P3.
   - One cross-step contract drift: the hub reads `update-status.json`, and `lifecycle` writes `update.json` (step 11 and 12 retrospectives).
3. Stops and step durations:
   - Step 1 stopped twice: once on its wait loop and once on missing seed version files. A seed commit fixed the second (`1945a98`).
   - Step 4 stopped on queue conflicts, and the coordinator fixed them.
   - Step 10 stopped twice on queue conflicts, and the coordinator fixed them.
   - Step 11's PR waited on a stale check until a rerun.
   - Step 12 stopped on the human test and then on the stale worktree.
   - Step durations, from P0 start to P4 end, ran 7 to 51 minutes. Step 1 took 2 h 45 min, because it ran partly by hand.
4. Initiative tooling gaps:
   - The merge queue doesn't resolve shared-doc or ADR id conflicts (pack entry 0000598).
   - A restart doesn't fast-forward the step worktree (0000599).
   - The queue trusts a stale pending check (0000599).
   - Setup doesn't ignore `plan/.initiative-ack` (0000597).
   - The status script counts merges from stale stop files.

## Keep

- Lanes and `After` lists, which ran up to three steps at once with no cross-step bug except the status file name (`## Steps` table).
- The Go gate set in every step, which held coverage above 90% (step build logs, P2 `Tests run:` lines).

## Change

- Avoid a `Blocked:` row for a fact the product can detect at runtime. When a human stop remains, offer a way past it before the run reaches it.
- Resolve shared-doc and ADR id conflicts in the merge queue (pack entry 0000598).
- Fix the hub's status file name (backlog entry 0000030).

## Actions

| Change | Owner | Lives in | Verified by | Filed as |
|--------|-------|----------|-------------|----------|
| Fix the hub's update status file name | next feature run | `src/cli/hub.go`, `src/lifecycle/status.go` | a test through `ccl hub start` with fakes | backlog entry 0000030, from this retrospective |
| Resolve shared-doc and ADR id conflicts in the queue | RAVINTIO Zero | `ravintio-zero/scripts/merge-queue.mjs` | a fixture merge of two parallel branches | pack entry 0000598, from this retrospective |
| Fast-forward a restarted step, and read the run conclusion for a stale check | RAVINTIO Zero | `ravintio-zero/scripts/initiative-run.mjs`, `merge-queue.mjs` | a driver test with a moved base | pack entry 0000599, from this retrospective |
| Chart no human stop for a fact the product can check at runtime | initiative coordinator | I-A Chart | review of the next chart | coordinator memory, from this retrospective |
