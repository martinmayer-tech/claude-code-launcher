---
title: "ADR 0000014: A one-shot launchd job runs the update and the restart"
summary: "ccl update and ccl restart start a launchd job that outlives the hub, closes every session, upgrades, and reopens the hub last."
status: "proposed"
component: "lifecycle"
version: "0.10.0"
---
# ADR-0000014 - A one-shot launchd job runs the update and the restart

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000018-update-restart
**Component:** lifecycle
**File:** `docs/adr/0000014-launchd-job-for-update-and-restart.md`
**Date:** 2026-11-24

## Context

An upgrade of Claude Code needs every session closed, and the hub session runs the command. A process that lives in the hub window stops when it closes that window. The job must outlive the hub, close every session, and reopen each one even when the upgrade fails.

## Decision

`ccl update` and `ccl restart` write a plist and run `launchctl bootstrap gui/{uid}`. They return a job id at once. The plist runs `ccl job-run {kind} {id}`, a hidden command, in the Aqua session of the user. launchd owns that process, so it survives the hub window.

The job reuses the step 8 job file. It snapshots with `IncludeHub`, so the hub closes with the others. It runs `brew upgrade --cask` in its own process group with a 10-minute timeout, then restores. A session records `hub` in `job.json`, and the reopen runs every non-hub session before the hub.

The job writes `update.json` with both `claude --version` values and the outcome. It cuts process output and drops each line that holds `http`, so no Remote Control URL reaches the file.

## Alternatives Considered

| Alternative | Pros | Cons | Why Rejected |
|-------------|------|------|-------------|
| A detached child process of `ccl` | No plist | A closed Terminal window can still stop it | The job must survive the hub window. |
| `nohup` and `disown` in a shell | Short | The shell owns the process group and the window owns the shell | Same weakness as the child process. |
| A permanent LaunchAgent | One plist | A loaded agent outlives its use and needs removal | The job runs once. |
| A second job file for the update | Separate state | Two files describe one close and reopen | One component owns one job. |

## Affected Components

| Component | Impact |
|-----------|--------|
| lifecycle | Gains the launcher, the updater, the status file, and the hub-last reopen. |
| cli | Registers `ccl update`, `ccl restart`, and the hidden `job-run`. |
| sessions, resume, registry | Unchanged. |

## Consequences

**Positive:**
- The hub can run `ccl update` and still return after the upgrade.
- Tests cover every outcome with fakes, and the plist passes `plutil -lint`.

**Negative:**
- A real run needs a GUI session, which CI lacks. The tests use a fake `launchctl`.
- The job closes its caller. No window shows the progress, so the status file and the log carry it.

**Risks:**
- A change to the `launchctl bootstrap` syntax breaks the launch. The error text reaches the user.

## Related ADRs

- ADR-0000012 - extends (the job file and the exactly-once reopen)
- ADR-0000001 - related-to (the standard library only)
