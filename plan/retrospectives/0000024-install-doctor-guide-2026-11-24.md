---
title: "Retrospective: 2026-11-24 - Install, doctor, and user guide"
summary: "A blameless review of the install, doctor, and user guide run and the changes it files."
status: "open"
---
# Retrospective: 2026-11-24 - Install, doctor, and user guide

> Path: `plan/retrospectives/0000024-install-doctor-guide-2026-11-24.md` for a run. Written by `ravintio-retrospective`.

**Mode:** run
**Subject:** 0000024-install-doctor-guide
**Date:** 2026-11-24

## Summary

The run shipped install, uninstall, a doctor with three levels, and the user guide. It had no blocked stop and no rework loop. The three Terminal probes could not run on a real Mac, so the human verifies them.

## What helped

- The chart decision for step 12 ruled out a wait for a recorded permission test. The run moved on at P0 (`plan/_archive/0000024-install-doctor-guide-2026-11-24/build-log.md`, P0 block).
- The fake runner and `terminal.Fake` let every test run with no window and no launchd job (`src/install/probe_test.go`).
- Real output from `pmset`, `defaults`, and `claude --help` on the build machine confirmed each parser before CI ran (`verification-report.md`).
- CI passed on the first PR push (`gh pr checks 14`).

## What slowed the work

- The gate-write hook stopped a write to `src/lifecycle/` until the design listed it. A P0 read of the shared packages would have listed it.
- The prose check rejected four commits for passive phrases and long sentences in plan and doc files. The first attempts of the plan and guide commits show it.
- The pack suites ran for about 20 minutes in each clean clone (build log, P3 block).

## Keep

- Check each parser against the real command output on the build machine, then record the result in the verification report.
- Start the baseline run in the background at P0, then write the plan while it runs.

## Change

- Read the shared packages that a step touches at P0, and list each one in the design's Component Paths.
- Run `prose-check.mjs check` on each doc before its first commit.
- Align the update status file name. `hub` reads `update-status.json`, and `lifecycle` writes `update.json`. No component writes `update-status.json`, so the hub never prints the update status.

## Actions

| Change | Owner | Lives in | Verified by | Filed as |
|--------|-------|----------|-------------|----------|
| List the shared packages a step touches in Component Paths at P0 | Pack maintainers | `.claude/skills/ravintio-orchestrator/references/orchestrator-p0-start-actions.md` | A run with no gate-write stop for a shared package | Not filed. The step reports it in the PR. |
| Run `prose-check.mjs check` on each doc before its first commit | Pack maintainers | `.claude/skills/ravintio-plan/SKILL.md` | A run with no prose-check commit rejection | Not filed. The step reports it in the PR. |
| Align the update status file name between `hub` and `lifecycle` | The human | `src/hub/start.go` and `src/cli/hub.go` | A test that reads the file that `lifecycle` writes | Not filed. Step 12 had no entry for it. The step reports it in the PR. |
