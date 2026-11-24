---
title: "ADR 0000008: Retry a failed resume once with --settings"
summary: "A resume that exits within 10 seconds retries once with remoteControlAtStartup in --settings, then fails."
status: "accepted"
component: "resume"
version: "0.4.0"
---
# ADR-0000008 - Retry a failed resume once with --settings

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000014-resume-session
**Component:** resume
**File:** `docs/adr/0000008-retry-resume-with-settings.md`
**Date:** 2026-11-23

## Context

`claude --resume {id} --remote-control {n}` may not turn on Remote Control. The initiative chart pre-approved a fallback with `--settings '{"remoteControlAtStartup":true}'`. A window that exits at once leaves a dead tab, and the registry would hold a false entry.

## Decision

After `Terminal.Open`, `Resume` watches the window tty for 10 seconds. If `claude` ends before then, the attempt failed. `Resume` closes that window and opens one more with the `--settings` pair. If the second attempt also fails, `Resume` closes the window and returns `ErrResumeFailed`. It writes a registry entry only after an attempt survives. The clock and the check of `claude` on a tty come from injected functions.

## Alternatives Considered

| Alternative | Pros | Cons | Why Rejected |
|-------------|------|------|-------------|
| Always pass `--settings` | One attempt | It hides a working flag and adds a second setting source | The chart prefers the plain flag first. |
| No retry | Simple | The operator repeats the command by hand | The chart asks for the fallback. |
| Parse the screen for a Remote Control banner | Detects the real state | Needs screen scraping and an Automation read | It is fragile and out of scope. |

## Affected Components

| Component | Impact |
|-----------|--------|
| resume | Sets the attempt order and the failure rule. |
| registry | Receives an entry only after a surviving attempt. |

## Consequences

**Positive:**
- A dead window never counts as a success.
- Tests run in no real time, with an injected clock.

**Negative:**
- A healthy resume waits 10 seconds before it reports success.

**Risks:**
- A session that ends for another reason inside 10 seconds triggers a pointless second window.

## Related ADRs

- ADR-0000006 - related-to

## Supersedes

- none

## Superseded By

- none
