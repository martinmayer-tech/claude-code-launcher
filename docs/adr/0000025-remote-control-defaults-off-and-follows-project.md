---
title: "ADR 0000025: Remote Control defaults to off and follows the project setting"
summary: "A missing or unknown setting means off, and each launch reads the project's current setting."
status: "accepted"
component: "projects"
version: "0.1.0"
---
# ADR-0000025 - Remote Control defaults to off and follows the project setting

**Skill:** [plan](../skills/ravintio-plan/SKILL.md)
**Feature:** 0000050-remote-control-setting
**Component:** projects
**File:** `docs/adr/0000025-remote-control-defaults-off-and-follows-project.md`
**Date:** 2026-11-27

## Context

`ccl open` and `ccl resume` always pass `--remote-control`. Anyone who controls the phone app can then drive each session. The human treats this as an attack vector and wants a choice for each project.

## Decision

Each project folder holds an optional `remote-control` file. The text `on` turns the setting on. A missing file, any other text, or a folder with no project means off. `ccl open`, `ccl resume`, and `ccl restore` read the setting at launch and pass `--remote-control` only when it is on. A resume never copies the old session's choice. The registry records the choice in a `remoteControl` field for display.

## Alternatives Considered

| Alternative | Pros | Cons | Why Rejected |
|-------------|------|------|-------------|
| Default on | Matches today's behaviour | Keeps the attack vector open | The human wants it off by default |
| A global setting | One switch | Cannot differ by project | The human asked for a setting in each project |
| A resume copies the old session's choice | Matches the past run | A stale choice outlives a change of mind | The chart pre-approved the current setting |

## Affected Components

| Component | Impact |
|-----------|--------|
| projects | Owns the `remote-control` file. Finds a project by folder. |
| sessions | Passes the flag only when asked. |
| resume | Passes the flag and the `--settings` fallback only when asked. |
| registry | Stores `remoteControl` in each entry. |
| cli | Reads the setting and passes it down. |

## Consequences

**Positive:**
- A new project is private until the human opts in.
- An unreadable file never turns the feature on.

**Negative:**
- A person who relied on the old default must run `ccl project set` once for each project.

**Risks:**
- A project that the lookup cannot match opens with Remote Control off. The failure is private, so the risk stays low.

## Related ADRs

- ADR-0000023 - related-to

## Supersedes

- none

## Superseded By

- none
