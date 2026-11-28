---
title: "ADR 0000032: Prune launchers by the uuid in the window title"
summary: "The prune keeps a launcher when a live window of a non-exited session carries its uuid, and skips files younger than one minute."
status: "accepted"
component: "terminal"
version: "0.1.0"
---
# ADR-0000032 - Prune launchers by the uuid in the window title

**Skill:** [plan](../skills/ravintio-plan/SKILL.md)
**Feature:** 0000054-launcher-cleanup
**Component:** terminal
**File:** `docs/adr/0000032-prune-launchers-by-window-title.md`
**Date:** 2026-11-27

## Context

Nothing removes a launcher after its session ends. On 2026-11-27 the folder held four launchers while one session ran. The registry entry stores no launcher path or uuid. The chart lists no schema change for this step. ADR 0000019 already ties a launcher to the uuid at the end of the window title.

## Decision

`ccl list` and `ccl close` build a keep set of uuids. The set holds the uuid of every live window except one that belongs to an `exited` entry. `terminal.PruneLaunchers` removes each regular file named `launcher-{uuid}.sh` outside the set when it is older than one minute. If the window list fails, the prune removes nothing. A removal failure never fails the command.

## Alternatives Considered

| Alternative | Pros | Cons | Why Rejected |
|-------------|------|------|-------------|
| Store the launcher path in `sessions.json` | Exact mapping for every entry | A schema change that the chart does not list | The step adds no schema change |
| Remove launchers by age only | No window list needed | Removes the launcher of a long-running session | Breaks a running session on restore |
| Parse the uuid from the launcher content | No title needed | The script holds the session id and not the uuid | No mapping exists |

## Affected Components

| Component | Impact |
|-----------|--------|
| terminal | Gains `PruneLaunchers` and `LauncherUUID` |
| sessions | Gains `PruneLaunchers`, which builds the keep set |
| cli | `ccl list` and `ccl close` call the prune |

## Consequences

**Positive:**
- The launcher folder holds only live launchers after a list or a close.
- No schema change.

**Negative:**
- Each list makes one extra window list call.
- A launcher of a live window with no registry entry stays, because the prune can't tell it from a new session.

**Risks:**
- A launcher that Terminal has not yet started could go. The one-minute cut-off and the failed-list rule cover it.

## Related ADRs

- ADR-0000019 - extends

## Supersedes

- None.

## Superseded By

- None.
