---
title: "Retrospective: 2026-11-26 - Terminal fixes initiative"
summary: "A blameless review of initiative 0000031, which made ccl work on real Terminal in 4 patch steps, and the changes it files."
status: "open"
---
# Retrospective: 2026-11-26 - Terminal fixes initiative

**Mode:** initiative
**Subject:** 0000031-terminal-fixes
**Date:** 2026-11-26

## Summary

All 4 steps shipped as v0.12.1 to v0.12.4, with no driver stop. `ccl doctor` now passes its Terminal checks on the MacBook. Most lost time came from the pack suite in step 2 and from a stream of hub windows before the fix reached the installed binary.

## What helped

- The real-Terminal suite ran inside step 1 and found a close fault that CI can't see (`plan/_archive/0000032-terminal-adapter-real-terminal-2026-11-25/build-log.md`, P2 block).
- The chart gave step 1 a profiled baseline of 29 seconds. The fix took `list.applescript` to 0.09 seconds with 14 windows open (`plan/_archive/0000032-terminal-adapter-real-terminal-2026-11-25/acceptance-evidence.md`).
- `## Decisions` rows covered every fork in steps 2 to 4, so no step stopped (`plan/_archive/0000031-terminal-fixes-initiative-2026-11-26/initiative.md`).
- The human test after step 1 caught nothing new, and the hub started once under the fixed binary (`~/Library/Application Support/ccl/hub-health.json`, 2026-11-26T06:48Z).

## What slowed the work

- Step 2 ran the pack suite twice, for its baseline and for P2. Each run took about 35 minutes, and CI runs neither. Steps 3 and 4 skipped the suite and shipped in 20 and 10 minutes (build logs of steps 2 to 4).
- Step 2's first baseline run stopped early, so the step ran it again (step 2 build log, P2 block).
- The installed binary still held the separator fault overnight. The hub supervisor retried every 10 minutes and left a window open after each failed start. Its log holds 237 failed opens (`~/Library/Application Support/ccl/logs/hub-supervisor.log`).
- The merge queue waited on a `prose` check that GitHub showed as pending after its run had passed. A rerun cleared it (PR #24).
- `initiative-activate.mjs` read PR #19 before CI had listed any check and stopped. A rerun merged the PR.
- Steps 2, 3, and 4 wrote no run retrospective. Each build report reads `Retrospective: none`, so this record has less step evidence.

## Initiative questions

1. Charted versus shipped: the chart held step 1 at first. Steps 2 to 4 joined after the human test, through PR #21. All 4 shipped with a `patch` bump, as charted. Versions follow merge order, so step 3 is v0.12.2, step 4 is v0.12.3, and step 2 is v0.12.4.
2. Friction that repeated across steps:
   - The pack suite as a baseline in steps 1 and 2. Steps 3 and 4 logged a departure and skipped it.
   - A build-log wall clock that didn't match the recorded times, in steps 1 and 2.
3. Stops and step durations:
   - The chart planned one human stop after step 1. The human was present, and the test passed.
   - The driver stopped on nothing.
   - Step 1 took 29 minutes, step 3 took 20, and step 4 took 10. Step 2 took 91 minutes, mostly pack-suite time.
4. Initiative tooling gaps:
   - The pack suite runs as a step baseline although CI doesn't run it (Zero entry 0000603).
   - The queue trusts a stale pending check (Zero entry 0000599).
   - `initiative-activate.mjs` treats a PR with no listed checks yet as a failure.
   - Ship wrote no run retrospective in 3 of 4 steps.

## Keep

- A profiled baseline and a speed target in the chart for any fix that has a measured cost (step 1 baseline row).
- A real-environment suite inside the step when the step session holds the grant it needs (step 1 acceptance evidence).

## Change

- Run the repo's CI list as the step baseline, not the pack suite (Zero entry 0000603).
- Make the activate script wait for the first check before it reads the result.
- Find why ship skipped the run retrospective in steps 2 to 4.

## Actions

| Change | Owner | Lives in | Verified by | Filed as |
|--------|-------|----------|-------------|----------|
| Use the CI list as the step baseline | RAVINTIO Zero | `ravintio-zero/skills/ravintio-orchestrator/references/orchestrator-p0-start-actions.md` | a step whose baseline ends in under 5 minutes | Zero entry 0000603 |
| Wait for the first check in activation | RAVINTIO Zero | `ravintio-zero/scripts/initiative-activate.mjs` | a test with a fake `gh` that lists no check at first | not filed yet. A Zero driver held its lock at delivery, so the entry waits for that run to end. |
| Write the run retrospective in every step | RAVINTIO Zero | `ravintio-zero/skills/ravintio-ship/SKILL.md` | 4 run retrospectives from a 4-step initiative | not filed yet. A Zero driver held its lock at delivery, so the entry waits for that run to end. |
| Read the run conclusion for a stale check | RAVINTIO Zero | `ravintio-zero/scripts/merge-queue.mjs` | a queue test with a pending check on a passed run | Zero entry 0000599 |
