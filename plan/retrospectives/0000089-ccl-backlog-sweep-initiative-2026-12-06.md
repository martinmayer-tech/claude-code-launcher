---
title: "Retrospective: 2026-12-06 - ccl backlog sweep"
summary: "A blameless review of initiative 0000089, which shipped four backlog entries in four steps with three stops."
status: "open"
---
# Retrospective: 2026-12-06 - ccl backlog sweep

**Mode:** initiative
**Subject:** 0000089-ccl-backlog-sweep
**Date:** 2026-12-06

## Summary

All four steps shipped, and the `ccl` backlog is empty. Three stops needed the human. A wrong chart target caused one. The other two came from parallel steps that edited the same shared files.

## What helped

- Concurrency 3 ran steps 1, 3, and 4 at once after the restart. All three went from P0 to P4 in about 10 minutes (step build logs, `Pipeline start` and P4 `End` rows).
- Each step stopped on a `Blocked:` line rather than guessing. The `Resolved:` line in a step build log let the driver resume the step with no rerun of earlier phases (`plan/_archive/0000093-fix-the-stale-initiative-link-2026-12-06/build-log.md`).
- Steps filed pack gaps in Zero as they found them. Zero entries 0000795 to 0000797 and 0000799 came from the steps.

## What slowed the work

- The chart gave steps 1 and 2 separate lanes, but both edited `src/cli/component.yml` and four `docs/` files with `Last updated:` lines. The queue stopped on PR #69, and step 1 ran again from P0 (PR #69 closed, old work on `feat/0000090-project-names-from-path-old`).
- Step 4's pre-approved link target named the wrong archive. The step stopped one second into P0 (`plan/postmortems/2026-12-05-wrong-link-target-stop-in-step-4.md`).
- Step 4 merged during step 3's closing push, and CI failed PR #71 on a stale backlog index. The coordinator then found an ADR-0000037 collision with step 1 (`plan/postmortems/2026-12-06-stale-backlog-index-stop-in-step-3.md`).
- The watcher and the status script gave false signals. The watcher read the rule name "A `Blocked:` line" as a stop. The status script reported a stop from initiative 0000076's step 3 log, and it lagged the merged count.
- `initiative-activate.mjs --yes` stopped on "checks failed" before the checks of PR #67 had registered.

## Initiative questions

1. Charted versus shipped (steps, bumps, versions): all four steps shipped with the charted bump. Merge order set the versions, so none matched the chart. Step 2 shipped `v0.26.0`, step 4 `v0.26.1`, step 1 `v0.27.0`, and step 3 `v0.27.1`. The chart had 0.26.0, 0.27.0, 0.27.1, and 0.27.2 in step order.
2. Friction that repeated across steps: shared files. Steps 1 and 2 conflicted on `src/cli/component.yml`. Steps 1 and 3 conflicted on `src/tui/component.yml`, the registry docs, and the ADR id. Every step rewrote the same four `Last updated:` lines.
3. Each stop and how long each step took:
   - Step 4 stopped at 2026-12-05T01:46:37Z on the wrong target. The human approved the fix at 02:04, and the step resumed the next day. P0 to P4 then took 5 minutes, and PR #70 merged at 02:35.
   - Step 1's PR #69 hit a queue conflict on 2026-12-05. The rerun on 2026-12-06 took 10 minutes, and PR #72 merged at 02:44.
   - Step 3 stopped at 02:37:30Z on CI. The human approved the fix, the coordinator pushed at 03:16, and PR #71 merged at 03:26.
   - Step 2 took 5 minutes from P0 to P4 and merged as PR #68 with no stop.
4. Initiative tooling gaps:
   - The queue resolves no `component.yml` or `Last updated:` conflict, and chart lanes leave out these shared files.
   - A sibling merge during a closing push leaves the backlog index stale, and I-D Advance allows no fix.
   - This repo's copy of `id-collisions.mjs` matches 4-digit ADR ids only. Zero's copy matches 4 to 7 digits.
   - A step's migration proposal cites `plan/current-initiative/initiative.md`, which goes stale at delivery. `gate-write` blocks the coordinator from fixing it.
   - Activation, the watcher, and the status script each gave one false signal.

## Keep

- Concurrent steps in worktrees, with a `Resolved:` line to resume a stopped step (step 4 build log, driver output at 2026-12-06T02:21).
- Steps file pack gaps in Zero as they find them (Zero entries 0000795 to 0000799).

## Change

- Put steps that edit the same `component.yml` in one lane, or set one step's `After` list (PR #69 conflict).
- Check each pre-approved target at Chart (step 4 postmortem).
- Refresh the pack in this repo so the queue renumbers 7-digit ADR ids (`ravintio-zero/scripts/id-collisions.mjs`, line 22).

## Actions

| Change | Owner | Lives in | Verified by | Filed as |
|--------|-------|----------|-------------|----------|
| Chart lanes count shared doc and manifest edits | pack | `ravintio-zero/standards/roadmap-standards.md` | a chart test with two steps that edit one manifest | Zero 0000792, names this retrospective's PR #69 case |
| Check a pre-approved target at Chart | pack | the initiative skill | a chart test with a wrong target | Zero 0000794 |
| Allow a shared-file fix after a failed closing push | pack | I-D Advance in `roadmap-standards.md` | a test with two steps that each delete an entry | Zero 0000797 |
| Renumber a padded ADR title | pack | `ravintio-zero/scripts/id-collisions.mjs` | a renumber test | Zero 0000799 |
| Proposals cite the archived chart path | pack | the migration proposal template | a check on `src/` for `plan/current-initiative` | Zero 0000798 |
| Activate waits for the checks to register | pack | `ravintio-zero/scripts/initiative-activate.mjs` | an activation test | Zero 0000707 |
| The watcher ignores a rule name | pack | `ravintio-zero/scripts/initiative-watch.mjs` | a watcher test | Zero 0000717 |
| The status script reads the remote branch | pack | `ravintio-zero/scripts/initiative-status.mjs` | a status test | Zero 0000716 |
| Fix the stale chart link in the projects proposal | ccl | `src/projects/docs/migrations/proposed-projects-root-setting.md` | `grep -rn "plan/current-initiative" src` finds no match | backlog 0000095 |
| Refresh the pack in this repo | ccl | `ravintio-zero/` | `id-collisions.mjs` matches a 7-digit ADR id | not filed, reported to the human in the delivery report |
