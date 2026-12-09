---
title: "ADR 0000041: focus is its own terminal interface"
summary: "The terminal component gains a Focuser interface and the Backend gains Focus, so the tui runs no process."
status: "proposed"
component: "terminal"
version: "0.1.0"
---
# ADR-0000041 - Focus is its own terminal interface

**Feature:** 0000108-enter-brings-a-live-session-forward
**Component:** terminal
**File:** `docs/adr/0000041-focus-is-its-own-terminal-interface.md`
**Date:** 2026-12-09

## Context

`enter` on a live session in the TUI opens another session. The human needs a call that brings the session's Terminal window to the front. The `tui` component must run no process and import no other component. The initiative chart asks for `Focus(ctx, Window)` on the `terminal` interface and its fake.

## Decision

The `terminal` component adds a `Focuser` interface with `Focus(ctx context.Context, w Window) error`, beside `Lister` and `Sender`. `AppleScript` and `Fake` implement it. `AppleScript.Focus` runs a fixed `focus.applescript` with the window id as its only argv value, as ADR-0000005 requires. `Backend` gains `Focus(name string) (string, error)`. The `cli` backend reads the registry entry and calls `Focus`. The stack stays Go, as `design.md` declares.

## Alternatives Considered

| Alternative | Pros | Cons | Why Rejected |
|-------------|------|------|-------------|
| Add `Focus` to the `Terminal` interface | One interface | Every fake of `Open` and `Close` in `sessions`, `resume`, and `install` tests must add a method | The `Focuser` interface follows the `Lister` and `Sender` pattern and breaks no fake |
| `tui` runs `osascript` | No interface change | The component runs a process | The component manifest forbids it |
| Focus by tty | Matches the closer | Needs a window list on each press | The window id is already in the registry |

## Affected Components

| Component | Impact |
|-----------|--------|
| terminal | Gains `Focuser`, `focus.applescript`, `AppleScript.Focus`, and `Fake.Focus` |
| tui | Gains `Backend.Focus` and calls it |
| cli | Implements `Backend.Focus` |

## Consequences

**Positive:**
- The `tui` component stays free of processes and tests with a fake.
- No existing fake changes.

**Negative:**
- Every `Backend` implementation must add a method.
- The caller must hold a type that implements both `Terminal` and `Focuser`.

**Risks:**
- A closed window returns an error that the status line shows.

## Related ADRs

- ADR-0000005
- ADR-0000040
