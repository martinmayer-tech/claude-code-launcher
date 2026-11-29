---
title: "ADR 0000028: Link the three charmbracelet modules for the TUI"
summary: "The TUI links bubbletea, lipgloss, and bubbles. This amends ADR-0000001 for those modules and their dependencies."
status: "accepted"
component: "cli"
version: "0.1.0"
---
# ADR-0000028 - Link the three charmbracelet modules for the TUI

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000052-session-tui
**Component:** cli
**File:** `docs/adr/0000028-{slug}.md`
**Date:** 2026-11-28

## Context

ADR-0000001 limits `ccl` to the Go standard library. The TUI needs a model and update loop, colour and layout, and a key and help widget. Initiative 0000041 approved `bubbletea` v1.3.10, `lipgloss` v1.1.0, and `bubbles` v1.0.0 at chart time.

## Decision

Link those three modules at the pinned versions, with the modules they require. Each module has the MIT licence. `THIRD_PARTY_LICENSES.md` lists every linked module and its licence. CI keeps `govulncheck` as the vulnerability gate. ADR-0000001 stays in force for every other use.

## Alternatives Considered

| Alternative | Pros | Cons | Why Rejected |
|-------------|------|------|-------------|
| Write a raw ANSI screen | No dependency | Hand-written input and resize handling, and no tests for key events | The libraries cover input and layout. |
| `tview` or `tcell` | Rich widgets | A different model, and not on the approved list | The chart approved the charmbracelet set. |

## Affected Components

| Component | Impact |
|-----------|--------|
| cli | Links the modules through `tui`. |
| tui | Imports the modules. |

## Consequences

**Positive:**
- The model and update loop give testable key handling.
- A maintained library covers terminal quirks.

**Negative:**
- The supply chain surface grows by the three modules and their requirements.
- The binary grows.

**Risks:**
- A vulnerable release needs a version bump and a new build.

## Related ADRs

- ADR-0000001 - amends
- ADR-0000027 - related-to

## Supersedes

- Amends ADR-0000001 for the three modules only. ADR-0000001 stays in force for every other use.

## Superseded By

- none. ADR-0000034 amends the module paths and versions.
