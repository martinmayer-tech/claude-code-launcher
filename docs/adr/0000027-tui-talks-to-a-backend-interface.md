---
title: "ADR 0000027: The TUI talks to a backend interface"
summary: "The tui component calls a Backend interface that the cli component implements, so tui imports no other component."
status: "accepted"
component: "tui"
version: "0.1.0"
---
# ADR-0000027 - The TUI talks to a backend interface

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000052-session-tui
**Component:** tui
**File:** `docs/adr/0000027-{slug}.md`
**Date:** 2026-11-28

## Context

The TUI must open, resume, and close sessions. The commands already do this through the `sessions`, `resume`, `registry`, `projects`, and `lifecycle` packages. A test needs fakes for every call.

## Decision

Create a `tui` component with a `Backend` interface, and the types `Project`, `Session`, and `PastSession`. The `tui` package imports no repo package. The `cli` component implements `Backend` over the existing packages and passes it to `tui.Run`. A fake `Backend` in tests records each call.

## Alternatives Considered

| Alternative | Pros | Cons | Why Rejected |
|-------------|------|------|-------------|
| Import the real packages in `tui` | Less glue code | Tests need real terminals and registries, and `tui` owns knowledge of five components | A fake backend gives fast deterministic tests. |
| Shell out to `ccl` subcommands | No Go coupling | Slow, and output parsing is fragile | The commands already expose Go packages. |

## Affected Components

| Component | Impact |
|-----------|--------|
| tui | New component. It owns no data. |
| cli | Implements the backend and starts the program. |

## Consequences

**Positive:**
- Tests drive the model with a fake backend and need no terminal.
- The `tui` component has one dependency direction.

**Negative:**
- The `cli` adapter adds glue code that needs its own tests.

**Risks:**
- A new backend call needs a change in both components.

## Related ADRs

- ADR-0000002 - related-to
- ADR-0000023 - related-to

## Supersedes

- none

## Superseded By

- none
