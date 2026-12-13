---
title: "Retrospective: 2026-12-13 - ccl knows where work stands"
summary: "A blameless review of initiative 0000114, its five steps, its stops, and the changes it files."
status: "open"
---
# Retrospective: 2026-12-13 - ccl knows where work stands

**Mode:** initiative
**Subject:** 0000114-ccl-knows-where-work-stands
**Date:** 2026-12-13

## Summary

All five steps shipped, as versions 0.32.2 to 0.36.0, with the bumps the chart planned. Three steps merged on the day of activation. The last two waited three days, first on a usage limit and then on a new Go advisory that failed CI for every PR.

## What helped

- Two chart decisions pre-approved merges of stamp lines and docs. On 2026-12-13, step 3 merged eight conflicted files with no stop. Evidence: commits `dfaf933` and `4f91d35`, and the step 3 build log line "Merge: the initiative branch after step 4 landed".
- Each build log named the cause and the fix of its stop. Step 3 resumed after three days and needed no new diagnosis (`plan/postmortems/2026-12-13-govulncheck-ci-stop-in-step-3.md`).
- Subagents ran each TDD unit and each review. The step 3 review found a reused-tty fault before the PR (`plan/postmortems/2026-12-13-reused-tty-rework-in-req-002.md`).

## What slowed the work

- The five-hour usage limit stopped the driver at 14:27 on 2026-12-10. The run then waited for a human restart (`plan/.initiative-logs/step-3.attempt-14.log`, last line a `rate_limit_event` of status `rejected`).
- Go advisory GO-2026-7038 failed `govulncheck` on every PR into the initiative branch. No step owned `go.mod`, and `gate-write` refused the fix in the coordinator session. The human approved a one-file bypass, and PR #98 landed the fix (commit `fc5866f`).
- A step's CI poll had no limit and waited 15 minutes for a check that GitHub never started. PR #96 conflicted with its base after step 4 merged (step 3 log, no change from 12:41 to 12:56 on 2026-12-13).
- The coordinator reserved backlog id 0000125 while step 3 held the same id on its unmerged branch. Step 3 renumbered its entries to 0000126 and 0000127 (step 3 `Resolved:` line, 2026-12-13T12:39:40Z).

## Initiative questions

1. Charted versus shipped (steps, bumps, versions): all five steps shipped with the charted bump, four minor and one patch. Merge order differed from chart order: step 5 shipped as 0.32.2, then step 1, step 2, step 4, and step 3 as 0.36.0. The run added four coordinator PRs:
   - #93 and #94 added chart decisions.
   - #98 pinned Go 1.27.5.
   - #97 filed entry 0000125.
2. Friction that repeated across steps: merge conflicts in shared files. Step 1 stopped on stamp lines, and step 4 stopped twice on docs (`plan/postmortems/2026-12-10-stamp-line-merge-stop-in-step-1.md`, `plan/postmortems/2026-12-10-docs-merge-stops-in-step-4.md`). After the two chart decisions, these conflicts caused no further stop. Id clashes repeated too: one backlog id and one ADR number.
3. Each stop and how long each step took:

   | Step | Merged | Time from activation (2026-12-10 12:57) | Stops |
   |------|--------|------------------------------------------|-------|
   | 5 | 2026-12-10 13:12 | 15 minutes | none |
   | 1 | 2026-12-10 13:37 | 40 minutes | Stamp-line merge stop. PR #93 added a chart decision. |
   | 2 | 2026-12-10 14:21 | 1 hour 24 minutes | none. P2 shipped an unbounded wait time, which P3 found (`plan/postmortems/2026-12-10-unbounded-wait-start-in-step-2.md`). |
   | 4 | 2026-12-13 12:40 | 2 days 23 hours | Two docs merge stops, then PR #94. Usage-limit stop. Queue stop on `govulncheck`, cleared by PR #98. |
   | 3 | 2026-12-13 13:08 | 3 days | Usage-limit stop. `Blocked:` on `govulncheck`, cleared by PR #98. A 15-minute CI poll stall. |

   The human restarted the driver at 22:34 on 2026-12-10 and again at 12:38 on 2026-12-13.
4. Initiative tooling gaps:
   - The CI poll in ship has no time limit and no mergeable check (zero 0000908).
   - The driver does not resume after a usage limit resets (zero 0000909).
   - The coordinator counter misses ids on unmerged step branches (zero 0000910).
   - `gate-write` gives the coordinator no path for an approved code-file fix (zero 0000911).
   - The `## Merges` table records the ready time as the merge time. The watcher printed no event when step 4 merged (zero 0000912).
   - `initiative-status.mjs` counted 3 merged while the remote showed 4. Zero entry 0000716 already covers this.

## Keep

- Pre-approve merges of stamp lines and docs in the chart. After those rows landed, no step stopped on a shared-file conflict (`4f91d35`, step 3 build log, 2026-12-13).
- Write a postmortem at each `Resolved:` line. The records let a later session resume with no new diagnosis (`plan/postmortems/`).

## Change

- Run the CI gates on the initiative branch at activation, so an inherited failure stops the chart before step 1 (`plan/postmortems/2026-12-13-govulncheck-ci-stop-in-step-3.md`).
- Give the ship-phase CI wait a time limit and a mergeable check (step 3 log, 2026-12-13 12:41 to 12:56).
- Resume the driver after a usage limit resets (`plan/.initiative-logs/step-3.attempt-14.log`).

## Actions

| Change | Owner | Lives in | Verified by | Filed as |
|--------|-------|----------|-------------|----------|
| Run `govulncheck` on the initiative branch at activation | pack and ccl CI | `ravintio-zero/scripts/initiative-activate.mjs` | An activation test with a failing gate | ccl `plan/backlog/0000128-run-govulncheck-on-the-initiative-branch-at-activation`, from the step 3 retrospective |
| Limit the ship CI wait and merge the base when the PR conflicts | pack | ship instructions | A step run against a conflicting PR | zero `plan/backlog/0000908-step-ci-poll-never-ends-on-a-conflicting-pr`, naming this retrospective |
| Resume after a usage limit resets | pack | `ravintio-zero/scripts/initiative-run.mjs` | A driver test with a `rate_limit_event` line | zero `plan/backlog/0000909-driver-stops-at-the-usage-limit-without-resume`, naming this retrospective |
| Share one id counter across an initiative's sessions | pack | `ravintio-zero/scripts/reserve-id.mjs` | A test with ids on an unmerged step branch | zero `plan/backlog/0000910-coordinator-id-clashes-with-step-branch-ids`, naming this retrospective |
| Give the coordinator a single-use approval path for a code-file fix | pack | `gate-write` hook | A hook test with one approved path | zero `plan/backlog/0000911-coordinator-cannot-land-an-approved-code-fix`, naming this retrospective |
| Record the merge commit time and print a merge event | pack | merge queue and watcher | A queue test that compares the commit time | zero `plan/backlog/0000912-merges-table-records-ready-time`, naming this retrospective |
