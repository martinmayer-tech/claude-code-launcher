---
title: "Scope - Update and restart as a launchd job"
summary: "Defines explicit boundaries of what is in scope and out of scope."
status: "active"
version: "0.10.0"
---
# Scope - Update and restart as a launchd job

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000018-update-restart
**Version:** 0.10.0

## In Scope

- `ccl update` and `ccl restart`, each with a job id and a `--json` form.
- The hidden `job-run` command that the launchd job calls.
- The plist, the launcher, and the `launchctl bootstrap` and `bootout` calls.
- The cask lookup, the upgrade with a 10-minute timeout, and the two `claude --version` reads.
- The status file `update.json`.
- The hub-last reopen and the `hub` field in `job.json`.

## Out of Scope

- The hub session and its supervisor. Steps 10 and 11 own them.
- A command that prints the status file. The doctor in step 12 may read it.
- A retry of a failed upgrade.
- Any change to how `close` or `resume` work.

## Deferred

Nothing deferred.
