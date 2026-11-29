---
title: "ADR 0000034: Move the TUI to Bubble Tea v2"
summary: "The tui package replaces the three v1 Charm modules with their v2 versions to remove the start-up terminal query."
status: "accepted"
component: "tui"
version: "0.1.0"
---
# ADR-0000034 - Move the TUI to Bubble Tea v2

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000065-tui-bubbletea-v2
**Component:** tui
**File:** `docs/adr/0000034-move-the-tui-to-bubble-tea-v2.md`
**Date:** 2026-11-29

## Context

Package `init` in `bubbletea` v1.3.10 calls `lipgloss.HasDarkBackground()`. The call runs in every `ccl` command that writes to a terminal. A terminal that doesn't answer the OSC 11 query delays the command by up to 5 seconds. A timing run on 2026-11-29 measured 5.02 seconds for `ccl --help` and for `ccl project list`.

## Decision

The `tui` package imports `charm.land/bubbletea/v2`, `charm.land/lipgloss/v2`, and `charm.land/bubbles/v2` in place of the v1 modules. A timing run in a silent pseudo terminal checks the result. If a command still waits, `ccl tui` starts a second binary `ccl-tui`, and `ccl install` places and signs it beside `ccl`.

## Alternatives Considered

| Alternative | Pros | Cons | Why Rejected |
|-------------|------|------|-------------|
| A second binary `ccl-tui` now | Keeps the v1 modules and fixes the delay | Changes the install and signing steps | The chart keeps it as the fallback, because v2 may fix the query. |
| Stay on v1 and set an environment variable | No code change | A user has to set it, and the default stays slow | No variable disables the `init` call. |

## Affected Components

| Component | Impact |
|-----------|--------|
| tui | Ports the model, keys, views, run function, and tests to the v2 API. |
| cli | Changes only if the fallback runs. |
| install | Changes only if the fallback runs. |

## Consequences

**Positive:**
- Every `ccl` command starts with no terminal query.
- Step 3 builds Piyo on the current Charm API.

**Negative:**
- The port touches every file in `tui`.
- Three new module paths widen the supply chain.

**Risks:**
- The v2 API may change how a state looks. Images before and after check it.

## Related ADRs

- ADR-0000028 - amends

## Supersedes

- none

## Superseded By

- none
