---
title: "Feature Brief - Animated kawaii characters in the TUI"
summary: "Adds a cast of animated kaomoji characters that show each session's state in the TUI."
status: "approved"
version: "0.1.0"
---
# Feature Brief - Animated kawaii characters in the TUI

**Feature ID:** 0000055-tui-animated-characters

## Business Goal

The TUI from step 4 shows each session's state as text. The human wants the TUI to feel playful, so a cast of original kaomoji characters shows each state at a glance. The animation costs no idle timer and has an off switch.

## Features

| Feature | User Stories | Priority | Wave |
|---------|-------------|----------|------|
| Character cast | US-001: As a launcher user, I see a character beside each session that shows its state, so that I read the state at a glance. | must-have | 1 |
| Animation | US-002: As a launcher user, I see the characters move while a session opens, closes, or fails, so that the screen feels alive. | must-have | 1 |
| Motion off switch | US-003: As a launcher user, I turn motion off with `--no-motion` or a `motion` setting, so that the screen stays still. | must-have | 1 |
| Aligned frames | US-004: As a launcher user, I see every frame of a character at the same width, so that the rows don't jump. | must-have | 1 |

## Waves

One wave.

| Wave | Features Included | Ships When |
|------|-------------------|------------|
| 1 | All four features | CI is green and the three observable conditions have tests |

## Target Architecture

### Components

| Component | Type | New or Existing | Responsibility |
|-----------|------|-----------------|---------------|
| tui | component-pack | existing | Characters, frame lists, animation timers, and the motion option |
| projects | component-pack | existing | The `motion` setting file |
| cli | component-pack | existing | `--no-motion`, `ccl motion`, and the motion value for `tui.Run` |

### Data Ownership

| Data Store | Owner Component | Shared With |
|------------|----------------|-------------|
| `~/Library/Application Support/ccl/motion` | projects | cli (through the store) |

### Integration Points

| From | To | Method | Contract |
|------|-----|--------|----------|
| cli | projects | Go call | `Store.Motion` and `Store.SetMotion` |
| cli | tui | Go call | `tui.Run` takes a motion flag |

## Stack

| Concern | Decision |
|---------|----------|
| Language | Go 1.27 |
| Runtime | go |
| Framework | Bubble Tea v1.3.10 |
| Frontend | none |
| Database | none |
| ORM | none |
| Testing | go test |
| IaC | none |
| Cloud | none |
| Compute | none |
| CI | GitHub Actions |
| Build target | local |

## Scope Boundaries

### In Scope
- Five characters: Mochi (happy, sleepy, dizzy), Neko, Hamu, and the bye wave
- Animation timers that run only while a character animates, plus a slow idle blink
- `--no-motion` and a persisted `motion` setting
- The docs, the ADR, and the migration proposal for the setting file

### Out of Scope
- Piyo, which needs an update action that the TUI doesn't have
- A waiting-for-input state, which the registry doesn't report
- A new module such as `harmonica`

### Deferred
- Piyo the chick waits for a TUI key that runs `ccl update`.
- The sleepy Mochi for a session that waits for input waits for a registry status that reports it. Until then sleepy Mochi shows an exited session.

## Non-Functional Requirements

| NFR | Target | Measurement |
|-----|--------|-------------|
| Idle cost | With no session running or failed, the model schedules no animation tick | A model test counts scheduled ticks |
| Quality | At least 80% statement coverage across the repo | `scripts/coverage-gate.sh 80` |

## Constraints and Assumptions

### Constraints
- The `tui` package imports no other package of the repo.
- No new Go module.

### Assumptions
- Terminal.app draws the chosen glyphs at the width that `go-runewidth` reports - impact if wrong: a row shifts by one column.

## Scenario Paths

**Happy path:** The human runs `ccl`. Each running session shows a smiling Mochi that blinks every few seconds. Opening a session sends Neko across the project row. Closing one makes the row wave and fade.

> A running session shows a happy Mochi. Open, close, snapshot, and restore each play their character.

**First-run path:** With no project or session, no character shows and no animation tick runs.

> The empty lists show their text lines and the model schedules no animation tick.

**Error / sad path:** A lost session shows a dizzy Mochi with twinkling sparks. A failed backend call stops the character that its action started.

> A lost or unknown session shows dizzy Mochi. A failed action clears its character.

**Cross-session continuity:** The TUI holds no animation state beyond the screen. A new TUI starts every character from its first frame.

> Quitting keeps no state. The `motion` setting file is the only stored value.

## Acceptance Criteria

- [ ] AC-1: A test sends tick messages to the TUI model and gets the expected frame sequence for each state.
- [ ] AC-2: With `--no-motion`, the model schedules no tick.
- [ ] AC-3: Every frame of a character renders at the same column width, as `go-runewidth` measures it.
