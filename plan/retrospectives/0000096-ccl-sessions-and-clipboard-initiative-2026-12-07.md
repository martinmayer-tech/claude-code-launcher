---
title: "Retrospective: 2026-12-07 - ccl sessions and clipboard"
summary: "A blameless review of initiative 0000096, which shipped three backlog entries in three steps with three stops on step 2."
status: "open"
---
# Retrospective: 2026-12-07 - ccl sessions and clipboard

**Mode:** initiative
**Subject:** 0000096-ccl-sessions-and-clipboard
**Date:** 2026-12-07

## Summary

All three steps shipped. Steps 1 and 3 ran from P0 to merge in about 40 minutes with no stop. Step 2 stopped three times. A chart key clash caused the first stop. A driver gap and a GitHub hold on its CI runs caused the other two.

## What helped

- Two lanes let steps 1 and 3 run at once. Each went from P0 to P4 in under 7 minutes (`Pipeline start` and P4 `Complete:` lines in `plan/_archive/0000099-sessions-match-by-session-id-2026-12-07/build-log.md` and `plan/_archive/0000101-fix-the-stale-chart-link-2026-12-07/build-log.md`).
- Step 2 stopped at P0 on the key clash before it wrote code. The human then chose a better design, copy on select, with no rework (`Blocked:` line at 14:01 and `Resolved:` line at 18:41 in `plan/_archive/0000100-copy-and-paste-in-the-tui-2026-12-07/build-log.md`).
- Once resolved, step 2 ran from P0 to P4 in 18 minutes (same build log, `Complete:` lines from 18:43 to 18:58).
- Steps filed pack gaps in Zero as they found them (Zero 0000851 to 0000853).

## What slowed the work

- The chart bound `c` to copy, but `c` already closes a session. Step 2 waited at P0 for 4 hours and 40 minutes for the human (`plan/postmortems/2026-12-07-key-clash-stop-in-step-2.md`).
- The driver missed the `Resolved:` line, because it had a time and a prefix in front. Step 2 finished, but the driver stopped on the old `Blocked:` line, and the coordinator added a bare `Resolved:` line (commit `b77c16c`).
- GitHub held the CI runs of the queue's version commit in `queued` from 19:13 to 23:40. GitHub refused to cancel or rerun them. The queue stopped after 600 seconds. An empty commit on the PR branch started new runs (commit `83b013e`).
- The coordinator's empty commit first landed on the initiative branch (commit `c2ff2d1`). The step worktree was gone, and the shell kept going after a failed `cd`. It changes no files, and the delivery reshape drops it.
- `git rm -r plan/current` and the `block-forced-add` hook each needed a second command at archive time, in steps 1 and 2 (`plan/retrospectives/0000099-sessions-match-by-session-id-2026-12-07.md`, `plan/retrospectives/0000100-copy-and-paste-in-the-tui-2026-12-07.md`).

## Initiative questions

1. Charted versus shipped (steps, bumps, versions): all three steps shipped with the charted bump. Merge order set the versions. Step 3 shipped `v0.27.2`, step 1 `v0.27.3`, and step 2 `v0.28.0`. Step 2's copy design changed from a `c` key to copy on select, and Cmd+V paste stayed as charted.
2. Friction that repeated across steps: the archive commands at ship. Steps 1 and 2 both met the staged-change refusal of `git rm -r` and the `block-forced-add` hook (Zero 0000852).
3. Each stop and how long each step took:
   - Step 3 started at 13:21 and merged as PR #76 at 13:43, with no stop.
   - Step 1 started at 13:21 and merged as PR #77 at 14:00, with no stop.
   - Step 2 stopped at 14:01 on the key clash. The human answered at 18:41. The step reached `Ready:` at 19:08.
   - The driver then stopped on the unread `Resolved:` line at 19:08. The coordinator cleared it at 19:09.
   - The queue stopped at 19:22 on CI runs GitHub held. The coordinator restarted CI at 23:41, and PR #78 merged at 23:50.
4. Initiative tooling gaps:
   - The driver clears a stop only on a bare `Resolved:` line (Zero 0000854).
   - The merge queue does not recover when GitHub holds its CI runs (Zero 0000855).
   - Chart does not check added keys against the keymap (Zero 0000853).
   - The `Merged at` cell for step 2 reads `2026-12-07T19:11:56Z`, the time the queue wrote the row. GitHub merged PR #78 at 23:50:41Z. The cell records the version commit, not the merge.
   - The status script listed the 19:22 queue stop after the new driver had queued PR #78 again.

## Keep

- A step stops at P0 on a chart fork rather than guessing. The stop cost time, but it led to a design the human preferred (step 2 build log).
- Separate lanes for steps that touch separate files. Steps 1 and 3 ran side by side with no conflict (PR #76 and PR #77).

## Change

- The driver reads a `Resolved:` line in the same form as a `Blocked:` line (`ravintio-zero/scripts/initiative-run.mjs`, line 525).
- The merge queue starts held CI runs again once before it stops.
- Chart checks each key a step adds against the keys the product already binds.

## Actions

| Change | Owner | Lives in | Verified by | Filed as |
|--------|-------|----------|-------------|----------|
| The driver reads a timed `Resolved:` line | pack | `ravintio-zero/scripts/initiative-run.mjs` | a block-read test with a timed `Resolved:` line | Zero 0000854, names this retrospective |
| The queue restarts CI runs GitHub holds | pack | the merge queue in `ravintio-zero/scripts/` | a queue test with only queued runs | Zero 0000855, names this retrospective |
| Chart checks added keys against the keymap | pack | the initiative skill | a chart test with a clashing key | Zero 0000853 |
| Ship archives `plan/current` in one command | pack | ship Step 4 | a ship test with a staged build log | Zero 0000852 |
