---
title: "ADR 0000020: Hang up the window programs before close"
summary: "close.applescript sends a hangup to every process on the window's tty before it closes the window, because a running program blocks the close on real Terminal."
status: "proposed"
component: "terminal"
version: "0.1.0"
---
# ADR-0000020 - Hang up the window programs before close

**Skill:** [plan](../skills/ravintio-plan/SKILL.md)
**Feature:** 0000032-terminal-adapter-real-terminal
**Component:** terminal
**File:** `docs/adr/0000020-hang-up-the-window-programs-before-close.md`
**Date:** 2026-11-25

## Context

The real-Terminal contract suite failed. `close ... saving no` returned success but left a window open when a program ran in it. Terminal asks the person to confirm, and the question blocks the close. A second close then found the window and succeeded again, so `ErrWindowNotFound` never appeared.

## Decision

`close.applescript` reads the window's tty, sends a hangup to each process on it with `ps` and `kill`, waits 0.3 seconds, and then closes the window. The command holds fixed text. The tty comes from Terminal, never from the caller. Closing a window ends its programs, as a confirmed close does.

## Alternatives Considered

| Alternative | Pros | Cons | Why Rejected |
|-------------|------|------|-------------|
| Click the confirm button through System Events | No signal | Needs the Accessibility grant | A second grant for a user |
| Change the Terminal profile to never ask | No signal | Changes the user's settings | Outside the adapter |
| Leave the window open | No change | `ccl close` does not close a running session | Fails the contract |

## Affected Components

| Component | Impact |
|-----------|--------|
| terminal | `Close` ends the programs in the window |
| lifecycle, sessions | A close ends a running session, as the command name says |

## Consequences

**Positive:**
- `Close` closes a window that runs a program.

**Negative:**
- A close loses unsaved work in the window's programs.

**Risks:**
- A program that ignores the hangup keeps the window open.

## Related ADRs

- ADR-0000019 - related-to

## Supersedes

- None.
