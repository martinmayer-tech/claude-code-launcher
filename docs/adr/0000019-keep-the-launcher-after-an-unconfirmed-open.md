---
title: "ADR 0000019: Keep the launcher after an unconfirmed open"
summary: "Open removes the launcher only when osascript failed before it opened a window. After a parse failure or a timeout the launcher stays."
status: "proposed"
component: "terminal"
version: "0.1.0"
---
# ADR-0000019 - Keep the launcher after an unconfirmed open

**Skill:** [plan](../skills/ravintio-plan/SKILL.md)
**Feature:** 0000032-terminal-adapter-real-terminal
**Component:** terminal
**File:** `docs/adr/0000019-keep-the-launcher-after-an-unconfirmed-open.md`
**Date:** 2026-11-25

## Context

`Open` deleted the launcher on every failure. After a parse failure the window already existed and Terminal had not yet run the launcher. The window then showed `zsh: no such file or directory`.

## Decision

`Open` removes the launcher only when osascript exits with an error that is not a timeout. After a parse failure or a timeout, the launcher stays. `Close` removes it by the title uuid.

## Alternatives Considered

| Alternative | Pros | Cons | Why Rejected |
|-------------|------|------|-------------|
| Always remove on failure | No stray files | Breaks a window that already exists | This caused the fault |
| Never remove on failure | Simplest | Leaves a file when no window opened | Leaks files with no owner |

## Affected Components

| Component | Impact |
|-----------|--------|
| terminal | `Open` changes its cleanup rule |
| install | The probe's `Close` removes the launcher by uuid |

## Consequences

**Positive:**
- Terminal can always start the launcher it must run.

**Negative:**
- A parse failure can leave one launcher file with mode 0700.

**Risks:**
- Stray launchers pile up if windows never close.

## Related ADRs

- None.

## Supersedes

- None.
