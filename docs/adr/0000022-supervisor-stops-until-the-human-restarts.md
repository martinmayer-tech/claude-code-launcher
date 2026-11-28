---
title: "ADR 0000022: The supervisor stops until the human restarts the hub"
summary: "After 3 failed starts the supervisor writes a stopped state that only ccl hub start clears."
status: "superseded"
component: "hub"
version: "0.1.0"
---
# ADR-0000022 - The supervisor stops until the human restarts the hub

**Skill:** [plan](../skills/ravintio-plan/SKILL.md)
**Feature:** 0000039-hub-supervisor-stops
**Component:** hub
**File:** `docs/adr/0000022-supervisor-stops-until-the-human-restarts.md`
**Date:** 2026-11-26

## Context

The supervisor allowed 3 starts in any 10 minutes. A hub that cannot start opened about 18 windows an hour without end. On 2026-11-26 this filled a MacBook with Terminal windows.

## Decision

After 3 starts inside the backoff window with no hub running, `Ensure` writes the state `stopped` to `hub-health.json` and opens nothing. Time never clears it. `ccl hub start` clears it through `hub.ClearStopped`. The state replaces the `unhealthy` state, which cleared on its own. The schema version stays 1, because old readers treat an unknown state as unhealthy.

A failed `Open` closes any new window titled `ccl:hub:...` that `List` shows, through the terminal interface.

## Alternatives Considered

| Alternative | Pros | Cons | Why Rejected |
|-------------|------|------|-------------|
| Longer backoff | No new state | Windows still open without end | Slows the fault only |
| Remove the launchd job on failure | Stops at the source | The hub then needs a manual agent install | Larger side effect |
| Bump the schema version | Explicit | Old readers drop the whole file | Not needed for an added value |

## Affected Components

| Component | Impact |
|-----------|--------|
| hub | New state, new export `ClearStopped`, window close on a failed start. |
| cli | `ccl hub ensure` prints the state. `ccl hub start` clears it. |

## Consequences

**Positive:**
- A hub that cannot start opens at most 3 windows.

**Negative:**
- A hub that fails once for a passing cause stays down until the human acts.

**Risks:**
- The human may not read the log line.

## Related ADRs

- None.

## Supersedes

- None.

## Superseded By

- ADR-0000031 - Remove the hub and clean up its install (0000053-remove-hub)
