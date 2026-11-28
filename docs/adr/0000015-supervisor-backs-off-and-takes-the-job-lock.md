---
title: "ADR 0000015: The supervisor backs off and takes the job lock"
summary: "ccl hub ensure reopens a missing hub, stops after three starts in ten minutes, and skips while an update job holds the lock."
status: "superseded"
component: "hub"
version: "0.11.0"
---
# ADR-0000015 - The supervisor backs off and takes the job lock

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000022-hub-supervisor
**Component:** hub
**File:** `docs/adr/0000015-supervisor-backs-off-and-takes-the-job-lock.md`
**Date:** 2026-11-24

## Context

If the hub window closes or crashes, the phone loses its only way in. A launch agent can reopen the hub. A broken hub would then open a new window each minute without end. An update job also closes the hub and reopens it, so a second opener would race the job.

## Decision

A launch agent runs `ccl hub ensure` at load and every 60 seconds. Each run takes `job.lock` through `lifecycle.TakeLock`. If a live process holds the lock, or `job.json` holds an open job, the run opens nothing and exits 0.

The run opens the hub only when the registry entry, the tty, and the process list show it gone. It records each start in `hub-health.json` before the start. If three starts fall within the last 10 minutes, the run writes `hub unhealthy` to that file, opens nothing, and exits 1.

The `hub` component owns `hub-health.json`. The `hub` component must not write the update status files, so the text `hub unhealthy` goes to its own file.

## Alternatives Considered

| Alternative | Pros | Cons | Why Rejected |
|-------------|------|------|-------------|
| `KeepAlive` in the plist | launchd restarts the process | The process is `ccl`, not the hub window, so it cannot see a closed window | It watches the wrong process. |
| A long-running supervisor process | Reacts at once | Needs its own pid, lock, and stop logic | The timer gives the same result with less state. |
| Write the status to `update-status.json` | One file for the hub to read | `hub` must not write the update status, and no component owns that file | It breaks the ownership rule. |
| Retry without a limit | The hub always returns | A broken hub opens a window each minute | It floods the screen. |

## Affected Components

| Component | Impact |
|-----------|--------|
| hub | Gains the supervisor, the health file, and the agent. |
| lifecycle | Exports `TakeLock` and `JobOpen`. |
| cli | Registers `ccl hub ensure` and `ccl hub agent`. |

## Consequences

**Positive:**
- The hub returns within about a minute of a failure.
- A broken hub stops after three starts.
- The supervisor never races an update.

**Negative:**
- The supervisor reopens a hub that the human closed on purpose. The human runs `ccl hub agent remove`.
- The agent runs `ccl` each minute, so it adds a short process to every minute.

**Risks:**
- A launchd user agent may fail to open a Terminal window. The human check finds that, and the backoff limits the damage.

## Related ADRs

- ADR-0000012 - related-to
- ADR-0000013 - related-to
- ADR-0000014 - related-to

## Supersedes

- none

## Superseded By

- ADR-0000031 - Remove the hub and clean up its install (0000053-remove-hub)

## Amended By

- ADR-0000022. The run writes the stopped state in place of `hub unhealthy`, exits 0, and stays stopped until `ccl hub start` clears it.
