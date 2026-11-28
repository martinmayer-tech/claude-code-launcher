---
title: "Retrospective: 2026-11-28 - Projects and TUI initiative"
summary: "A blameless review of initiative 0000041, which replaced the repo search and the hub with trusted projects and an animated TUI in 7 steps."
status: "open"
---
# Retrospective: 2026-11-28 - Projects and TUI initiative

> Path: `plan/retrospectives/0000041-projects-and-tui-initiative-2026-11-28.md`. Written by `ravintio-retrospective`.

**Mode:** initiative
**Subject:** 0000041-projects-and-tui
**Date:** 2026-11-28

## Summary

All 7 steps merged as v0.13.0 to v0.18.0, with the bumps the chart planned. Five steps each took under 20 minutes from start to merge. Step 3 and step 5 lost most of the elapsed time to stops that the approval route and the CI account caused.

## What helped

- `## Decisions` rows covered every fork that the steps met. No step stopped on an uncovered fork (`Decision applied` lines in all 7 build logs).
- The chart named both destructive stops in advance, so each step wrote its proposals in P1 and stopped at P2 (`plan/postmortems/2026-11-28-destructive-schema-stop-in-step-3.md`, `plan/postmortems/2026-11-28-destructive-schema-stop-in-step-5.md`).
- A concurrency of 3 let steps 1 and 6 run together. Steps 5 and 7 also ran together (pipeline starts in the step build logs).
- Running `go test ./...` and the CI gates as the baseline kept each P0 short. No step ran the pack suite (`## Decisions`, first row).
- In step 5, the coordinator committed the approval in the step worktree, and the stop lasted 46 minutes (commit `598b2b9`).

## What slowed the work

- Step 3 stopped for the `repos` removal at 02:42Z on 2026-11-27. PR #34 recorded the approval in the coordinator's chart at 03:48Z on 2026-11-28 (commit `85d6307`).
- That approval never reached step 3. The step reads the chart copy in its own worktree, which predates PR #34. The approval landed in the step only at 11:02Z (commit `d5bf435`).
- Before that commit, the step's auto mode refused an approval line that another session had left uncommitted in the worktree. No repo file records the refusal. The evidence is the coordinator session.
- The coordinator asked the human to resume the step 3 session in a terminal. The human asked the coordinator to do the work itself. At the second step 3 stop, the human asked the coordinator to pick the approach and move on (step 3 build log, line 136).
- `build-log-check.mjs` rule 7 reads the second field of a `Done:` line for `inline`. Steps 4 and 7 wrote `(inline, primary, ...)`, so the check passed units with no RED line (`ravintio-zero/scripts/build-log-check.mjs`, line 178).
- Parallel steps reserved the same number three times. Steps 1 and 6 both took ADR-0000023, and steps 5 and 7 both took ADR-0000029 (commits `c867fdb`, `c863cca`, `d2fbd5b`, and `29ede5e`).
- Steps 7 and 5 also both took backlog id 0000061 (commits `dd93ae7` and `28cdc68`).
- CI could not start for step 5, because the private repo reached its Actions billing limit. The stop lasted about 110 minutes until the human made the repo public (step 5 build log, `Blocked:` line at 14:41:47Z).
- Step 5 wrote `ready` before its closing push and merged without its archive or build report. Delivery wrote both (commit `9c58084`).
- Steps 5 and 6 shipped no run retrospective. Step 6 logged `Retrospective: none` with no reason (step 6 build report, line 31).

## Initiative questions

1. Charted versus shipped (steps, bumps, versions):
   - The chart held 7 steps, and all 7 merged. Six used a `minor` bump and step 6 used a `patch` bump, as charted.
   - Versions follow merge order: step 1 is v0.13.0, step 6 is v0.13.1, and step 2 is v0.14.0.
   - Step 3 is v0.15.0, step 4 is v0.16.0, step 7 is v0.17.0, and step 5 is v0.18.0 (chart `## Merges`).
   - Step 6 planned v0.12.5 and step 5 planned v0.17.0. Each shipped one version higher because a parallel step merged first (build log `Version:` lines).
   - The chart listed two destructive rows for step 5. Discovery found a third, the `hub` field of `job.json` (step 5 build log, P0 `Deviation:` line).
   - Step 3 dropped REQ-004, the doctor warning for an old `repos.json`, through PR #35 (commit `83d3538`).
   - Step 7 deferred Piyo and the waiting state to backlog entry 0000061 (`plan/retrospectives/0000055-tui-animated-characters-2026-11-28.md`).
2. Friction that repeated across steps:
   - Units with no RED line before `Done:` in steps 3, 4, and 7. Step 6 confirmed RED with a mutation check after the fact.
   - Per-worktree counters that gave parallel steps the same ADR or backlog id, in steps 1 and 6, and in steps 5 and 7.
   - The `gate-write` hook blocked a write in steps 1, 3, and 7 (step retrospectives 0000049, 0000051, and 0000055).
   - Lint findings after the code commit in steps 1 and 5 (`plan/postmortems/2026-11-27-lint-after-code-commit.md`, commit `cefe288`).
   - Prose-check breaches that cost commit retries in steps 2 and 6.
   - A missing run retrospective in steps 5 and 6.
3. Each stop and how long each step took: see the table under this list.
4. Initiative tooling gaps:
   - A chart change on the initiative branch does not reach a running or stopped step worktree.
   - The coordinator skill forbids the coordinator to edit a step, so a stopped step needs a human terminal action (`ravintio-zero/skills/ravintio-initiative/SKILL.md`, rule 1).
   - Rule 7 of `build-log-check.mjs` depends on the field order of the `Done:` line.
   - `reserve-id.mjs` reads the counter in each worktree, not a shared one (backlog entry 0000058).
   - `initiative-ready.mjs` writes `ready` without checking for the archive and the build report.
   - Activation does not probe whether GitHub Actions can start a job.

| Step | Feature | Start | Merged | Elapsed | Stops |
|------|---------|-------|--------|---------|-------|
| 1 | 0000049-project-config | 2026-11-27T02:09Z | 2026-11-27T02:19Z | 10 min | none |
| 6 | 0000054-launcher-cleanup | 2026-11-27T02:09Z | 2026-11-27T02:21Z | 12 min | none |
| 2 | 0000050-remote-control-setting | 2026-11-27T02:21Z | 2026-11-27T02:33Z | 12 min | none |
| 3 | 0000051-remove-repo-search | 2026-11-27T02:35Z | 2026-11-28T13:01Z | about 34 h | destructive removal, 32 h. Rule 7 findings at P3, 96 min. |
| 4 | 0000052-session-tui | 2026-11-28T13:02Z | 2026-11-28T13:21Z | 19 min | none |
| 7 | 0000055-tui-animated-characters | 2026-11-28T13:24Z | 2026-11-28T13:39Z | 15 min | none |
| 5 | 0000053-remove-hub | 2026-11-28T13:23Z | 2026-11-28T16:36Z | 3 h 13 min | destructive removals, 46 min. CI billing, about 110 min. |

## Keep

- A `## Decisions` row for each fork, and a stop row for each destructive change (`plan/_archive/0000041-projects-and-tui-initiative-2026-11-28/initiative.md`).
- The coordinator commits a human approval in the step worktree, as in step 5 (commit `598b2b9`).
- Concurrent steps on lanes that touch different files (chart `Lane` column).

## Change

- Let the coordinator apply a human approval in the step worktree and restart the driver, with no terminal chore for the human.
- Make every counter safe across worktrees, for ADR and backlog ids alike (backlog entry 0000058).
- Make rule 7 find `inline` in any field of the `Done:` line.
- Refuse `ready` until the step archive and the build report exist on the PR branch.
- Probe the Actions allowance at activation.

## Actions

| Change | Owner | Lives in | Verified by | Filed as |
|--------|-------|----------|-------------|----------|
| Allow the coordinator to commit an approval's status and `Resolved:` lines in the step worktree, then restart the driver | RAVINTIO Zero | `ravintio-zero/skills/ravintio-initiative/SKILL.md`, rule 1 and the stop section | A destructive stop that resumes with no human terminal action | not filed. The draft names this retrospective as the source. |
| Pass a chart decision added after a step starts to that step's worktree | RAVINTIO Zero | `ravintio-zero/scripts/initiative-run.mjs` | A test that adds a `## Decisions` row mid-run and sees it in the step copy | not filed. The draft names this retrospective as the source. |
| Share the ADR and backlog counters across step worktrees | RAVINTIO Zero | `ravintio-zero/scripts/reserve-id.mjs` | Two parallel steps get different ADR and backlog ids | 0000058, filed by step 2 |
| Match `inline` in any field of a `Done:` line | RAVINTIO Zero | `ravintio-zero/scripts/build-log-check.mjs`, check 7 | A test with `Done: U-x (inline, primary, ...)` and no RED that expects a finding | not filed. Entry 0000059 covers the timing of the check only. |
| Refuse `ready` before the closing push | RAVINTIO Zero | `ravintio-zero/scripts/initiative-ready.mjs` | A test where the PR branch still holds `plan/current/` and `ready` stays unwritten | not filed. The draft names this retrospective as the source. |
| Probe the Actions allowance at activation | RAVINTIO Zero | `ravintio-zero/scripts/initiative-activate.mjs` | A test with a fake `gh` that reports the billing error and expects a stop | not filed. The draft names this retrospective as the source. |
| Require a reason beside `Retrospective: none` | RAVINTIO Zero | `ravintio-zero/skills/ravintio-ship/SKILL.md`, Step 5 | A build-log check that flags a bare `Retrospective: none` | not filed. The draft names this retrospective as the source. |
