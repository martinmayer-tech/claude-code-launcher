---
title: "ADR 0000043: the registry reads the wait start from the session file"
summary: "The wait of an external session starts at statusUpdatedAt in its Claude Code session file."
status: "proposed"
component: "registry"
version: "0.1.0"
---
# ADR-0000043 - the registry reads the wait start from the session file

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000120-waiting-sessions-show-how-long
**Component:** registry
**Date:** 2026-12-10

## Context

An external session has no entry in `sessions.json`, so `ccl` holds no time for it. Its Claude Code session file holds `statusUpdatedAt`.

## Decision

The registry decodes `statusUpdatedAt` as Unix milliseconds, beside the four fields that it read before. A missing or unreadable value gives no start time, and the session stays listed. A session of `ccl` starts its wait at the `updatedAt` of its entry.

## Alternatives Considered

| Alternative | Pros | Cons | Why Rejected |
|-------------|------|------|-------------|
| Time the wait inside the TUI | Needs no new field | `ccl list` shows nothing, and a restart loses the time | The wait must survive a restart |
| Use the change time of the file | Needs no new field | Another write moves it | It does not mark the status change |

## Affected Components

| Component | Impact |
|-----------|--------|
| registry | Decodes one more field |
| cli | Passes the start time on |
| tui | Draws the wait text |

## Consequences

**Positive:**
- An external session shows its wait time at the first load.

**Negative:**
- `ccl` depends on one more field of an undocumented file format.

**Risks:**
- A Claude Code release renames the field, and the row shows no time.

## Related ADRs

- ADR-0000035

## Supersedes

- None

## Superseded By

- None
