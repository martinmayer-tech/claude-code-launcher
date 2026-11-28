---
title: "ADR 0000029: Animate with frame lists and on-demand timers"
summary: "The TUI draws characters from frame lists and runs a timer only while a character animates."
status: "accepted"
component: "tui"
version: "0.1.0"
---
# ADR-0000029 - Animate with frame lists and on-demand timers

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000055-tui-animated-characters
**Component:** tui
**File:** `docs/adr/0000029-{slug}.md`
**Date:** 2026-11-28

## Context

The chart approved `harmonica` v0.2.0 as a fallback, to use only if a frame list can't give the motion. It also set the rule that the tick runs only while a character animates. Every motion in the cast fits a frame list. Neko trots by padding, and the others swap strings.

## Decision

Draw each character from a frame list, and link no `harmonica` module. Run two timers. A slow blink timer fires every 3 seconds while a session runs. A fast animation timer fires every 400 ms while a character animates. With motion off, neither starts. Each timer runs at most once at a time, and the model starts it from the same function after each message.

A width test imports `github.com/mattn/go-runewidth`. The module already links as an indirect requirement, so `go.mod` lists it as direct and the build gains no module. `TestReq004GoModDirectRequiresAreApproved` allows it.

## Alternatives Considered

| Alternative | Pros | Cons | Why Rejected |
|-------------|------|------|-------------|
| Link `harmonica` for spring motion | Smooth movement | A new module for a text screen | No motion in the cast needs a spring. |
| One timer that never stops | Smaller code | The program wakes every 400 ms while idle | The chart sets the rule that the tick runs only while a character animates. |

## Affected Components

| Component | Impact |
|-----------|--------|
| tui | Adds `characters.go`, two timers, and a motion option. |

## Consequences

**Positive:**
- No new module and no idle wake-ups beyond the blink.
- A test drives each state with plain tick messages.

**Negative:**
- Motion stays at frame-list quality, with no easing.

**Risks:**
- A timer that never stops costs power. A model test counts the timers it schedules.

## Related ADRs

- ADR-0000027 - related-to
- ADR-0000028 - related-to

## Supersedes

- none

## Superseded By

- none
