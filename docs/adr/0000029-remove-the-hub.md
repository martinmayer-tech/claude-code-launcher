---
title: "ADR 0000029: Remove the hub and clean up its install"
summary: "The hub component, its supervisor job, and its files go. Install and uninstall delete leftovers from an earlier install."
status: "proposed"
component: "install"
version: "0.1.0"
---
# ADR-0000029 - Remove the hub and clean up its install

**Skill:** [plan](../skills/ravintio-plan/SKILL.md)
**Feature:** 0000053-remove-hub
**Component:** install
**File:** `docs/adr/0000029-remove-the-hub.md`
**Date:** 2026-11-28

## Context

The hub gave the phone app a way to launch sessions through Remote Control. The human treats that as an attack vector. The hub also left an empty window open, and the launchd supervisor reopened it within 60 seconds. The TUI from step 4 now gives local control.

## Decision

Delete the `hub` component and the `ccl hub` command. Drop the `hub` field from `sessions.json` and `job.json`. `ccl install` and `ccl uninstall` run a legacy cleanup that boots out `com.ccl.hub-supervisor`, deletes its plist, and deletes the hub folder, `hub-health.json`, and the supervisor log. The decoders ignore an old `hub` key.

## Alternatives Considered

| Alternative | Pros | Cons | Why Rejected |
|-------------|------|------|-------------|
| Keep the hub off by default | Smaller change | Dead code, and a path to phone control stays | The human wants it gone. |
| Leave old files in place | Less cleanup code | The supervisor job keeps reopening a hub | The job must stop. |

## Affected Components

| Component | Impact |
|-----------|--------|
| hub | Removed. |
| install | Gains the legacy cleanup and loses the agent and the hub probe. |
| registry, lifecycle, sessions, cli | Drop the hub flag and its handling. |

## Consequences

**Positive:**
- No empty window and no phone-control entry point.
- Less code and fewer checks.

**Negative:**
- A hub window that stays open after install joins the next snapshot as an ordinary session.

**Risks:**
- The cleanup deletes the wrong path. A test pins each path.

## Related ADRs

- ADR-0000013 - supersedes
- ADR-0000015 - supersedes
- ADR-0000022 - supersedes

## Supersedes

- ADR-0000013, ADR-0000015, ADR-0000022

## Superseded By

- none
