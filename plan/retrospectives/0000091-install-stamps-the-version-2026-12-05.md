---
title: "Retrospective: 2026-12-05 - install stamps the version"
summary: "A review of step 2 of initiative 0000089."
status: "open"
---
# Retrospective: 2026-12-05 - install stamps the version

**Mode:** run
**Subject:** 0000091-install-stamps-the-version
**Date:** 2026-12-05

## Summary

The step shipped an install script and a `dev` warning. It met no `Blocked:` stop and no rework.

## What helped

- The chart rows answered both design forks before P0 (`build-log.md`, the `Decision applied` lines).
- A stand-in `ccl` module let the script test run without `launchctl` or `codesign` (`src/cli/install_script_test.go`).

## What slowed the work

- The ship changelog replaced the iteration log, because both skills name one path (commits `docs(0000091): describe the install script and the dev warning` and `docs(0000091): write the changelog and the build summary`).
- The prose hook rejected a commit in P0 and one in P3, for a passive phrase and a long sentence. The log holds no line for either, so this record is the only trace.
- A `git add` with a variable and a `git rm` of a modified build log each failed once during ship. The log holds no line for either.

## Keep

- Verify a script by hand with a temporary `HOME`, in a clean clone (`verification-report.md`).

## Change

- Give the iteration log and the ship changelog separate paths.

## Actions

| Change | Owner | Lives in | Verified by | Filed as |
|--------|-------|----------|-------------|----------|
| Separate paths for the two change records | pack | `ravintio-zero/skills/` in the pack repo | A test on the two skill paths | Backlog entry 0000756 in the pack repo, uncommitted, naming this run |
