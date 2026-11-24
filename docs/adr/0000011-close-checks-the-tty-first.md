---
title: "ADR 0000011: A close checks the tty before it types"
summary: "ccl close types /exit only when a claude process on the entry's tty names the entry's session id. Any other non-shell process refuses the close."
status: "accepted"
component: "sessions"
version: "0.7.0"
---
# ADR-0000011 - A close checks the tty before it types

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000012-list-close-sessions
**Component:** sessions
**File:** `docs/adr/0000011-close-checks-the-tty-first.md`
**Date:** 2026-11-24

## Context

The registry stores a tty for each session. A person can reuse a tab, or Terminal can give a tty to a new window after the old one closes. Typing `/exit` into the wrong tab ends the wrong program. Sending `SIGTERM` to a wrong pid is worse.

## Decision

`Closer.Close` reads the processes on the entry's tty with `ps` before it acts. A `claude` process whose arguments name the entry's session id allows the close, whatever else runs on the tty. Without such a process, a `claude` process with another id refuses the close, and so does any other non-shell program. A tty that holds only shells means the session ended, so the close skips `/exit` and closes the window. The close signals only the pids that this read returned.

The close then runs a fixed timeline on an injected clock. It types `/exit`, waits 15 seconds, sends `SIGTERM`, and waits up to 10 more seconds. It polls every 500 milliseconds.

## Alternatives Considered

| Alternative | Pros | Cons | Why Rejected |
|-------------|------|------|-------------|
| Trust the registry tty and type at once | Fewer calls | A reused tab takes the text | It risks the wrong program. |
| Match the window title only | No `ps` call | The title does not show what runs in the tab | It cannot see a replaced program. |
| Send `SIGTERM` first | Faster | A session loses its chance to save state | `/exit` is the clean path. |
| Use real timers in tests | No clock type | Slow and flaky tests | The backlog entry asks for an injected clock. |

## Affected Components

| Component | Impact |
|-----------|--------|
| sessions | Holds the tty check, the timeline, and the clock. |
| terminal | Supplies `List` and `Send`. |
| cli | Prints the refusal and exits 1. |

## Consequences

**Positive:**
- A close never types into a program that it did not start.
- Tests cover every timeline branch with no real wait.

**Negative:**
- The session-id match depends on the `claude` argv form.
- A tab that runs an unknown non-shell program blocks the close until the user ends it.

**Risks:**
- A new `claude` argv form breaks the match. A test pins each form that `ccl` uses.

## Related ADRs

- ADR-0000006 - related-to (the launcher script that starts `claude`)
- ADR-0000003 - related-to (the registry owns `sessions.json`)
