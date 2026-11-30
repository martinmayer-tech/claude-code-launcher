---
title: "Retrospective: 2026-11-30 - Project add saves config only"
summary: "A blameless review of step 1 of initiative 0000076, and the change it files."
status: "open"
---
# Retrospective: 2026-11-30 - Project add saves config only

> Path: `plan/retrospectives/0000077-project-add-config-only-2026-11-30.md`. Written by `ravintio-retrospective`.

**Mode:** run
**Subject:** 0000077-project-add-config-only
**Date:** 2026-11-30

## Summary

The step removed the open call from `ccl project add` and updated the help, the contracts, and the guide. The run took 11 minutes with 0 self-corrections and green CI on the first push.

## What helped

- The chart's `## Decisions` rows named the success line, the help change, and the baseline command, so P0 asked no question (`plan/_archive/0000077-project-add-config-only-2026-11-30/build-log.md`, lines `Decision applied`).
- A fake opener with a call counter made the central criterion a one-line assertion (`src/cli/project_test.go`, `TestReq001AddOpensNoWindow`).
- Running the CI gates locally before the commit meant CI passed on the first run (`CI duration` line in the build log).

## What slowed the work

- `prose-check` rejected 4 commits for passive phrases in plan files, such as the first draft of the happy-path line (commits `332afce` and `0fee501`).
- `build-log-check.mjs` rejected `RED:` and `GREEN:` lines that carried detail text. The fix touched 5 lines at ship (build log, `Fix the unit markers` commit).

## Keep

- Chart rows that pre-approve the success text and the baseline command (`## Decisions` in `plan/_archive/0000076-tui-projects-and-colour-initiative-2026-11-30/initiative.md`).

## Change

- State the exact `RED:` and `GREEN:` line form in the implement skill, and run `build-log-check.mjs` at the end of P2 (`build-log-check` findings at ship).

## Actions

| Change | Owner | Lives in | Verified by | Filed as |
|--------|-------|----------|-------------|----------|
| State the marker form and check the log at the end of P2 | pack maintainers | `.claude/skills/ravintio-implement/SKILL.md` | `build-log-check.mjs` passes at P2 | `plan/backlog/0000081-unit-marker-format-in-implement-skill/entry.md` |
