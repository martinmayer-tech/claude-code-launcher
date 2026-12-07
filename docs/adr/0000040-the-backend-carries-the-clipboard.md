---
title: "ADR 0000040: the backend carries the clipboard"
summary: "The tui component copies and pastes through two Backend methods, and the cli backend runs pbcopy and pbpaste."
status: "accepted"
component: "tui"
version: "0.1.0"
---
# ADR-0000040 - The backend carries the clipboard

**Feature:** 0000100-copy-and-paste-in-the-tui
**Component:** tui
**File:** `docs/adr/0000040-the-backend-carries-the-clipboard.md`
**Date:** 2026-12-07

## Context

Terminal.app ignores OSC 52, so the TUI can't write the macOS clipboard through the terminal. The `tui` component must run no process and must import no other component.

## Decision

`Backend` gains `Copy(text string) error` and `Paste() (string, error)`. The `cli` backend runs `/usr/bin/pbcopy` and `/usr/bin/pbpaste` with no shell. Both binaries ship with macOS, so neither is a new dependency. The stack stays Go, as `design.md` declares.

## Alternatives Considered

| Alternative | Pros | Cons | Why Rejected |
|-------------|------|------|-------------|
| OSC 52 | No process | Terminal.app ignores it | It does not reach the clipboard |
| `tui` runs `pbcopy` | No interface change | The component runs a process | The component manifest forbids it |
| A clipboard library | Portable | A new dependency | The product targets macOS only |

## Affected Components

| Component | Impact |
|-----------|--------|
| tui | Gains two interface methods and calls them |
| cli | Implements them with `pbcopy` and `pbpaste` |

## Consequences

**Positive:**
- The `tui` component stays free of processes and tests with a fake.

**Negative:**
- Every `Backend` implementation must add two methods.

**Risks:**
- A missing `pbcopy` shows an error on the status line.

## Related ADRs

- ADR-0000039
