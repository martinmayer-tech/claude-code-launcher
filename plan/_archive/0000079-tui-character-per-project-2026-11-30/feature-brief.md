---
title: "Feature Brief - More animation for the TUI characters"
summary: "The existing TUI characters gain more frames, idle actions, status transitions, and bigger sprites in the right pane."
status: "approved"
version: "0.1.0"
---
# Feature Brief - More animation for the TUI characters

**Feature ID:** 0000079-tui-character-per-project

## Business Goal

Each TUI character loops two or three frames, and every running session shows the same happy Mochi loop. The human said the characters are fun and asked for more animation of the existing characters, drawn bigger and more expressive. The step does not add a character or a character per project.

## Features

| Feature | User Stories | Priority | Wave |
|---------|-------------|----------|------|
| Richer loops | As a launcher user, I see each character blink, glance, and bounce, so that the rows feel alive. | must-have | 1 |
| Idle actions | As a launcher user, I see a character yawn or stretch now and then, so that the loop does not repeat in a fixed rhythm. | must-have | 1 |
| Status transitions | As a launcher user, I see Mochi fall asleep when a session starts waiting, wake when it runs again, and wave when it exits. | must-have | 1 |
| Row offsets | As a launcher user, I see the rows move out of step. | must-have | 1 |
| Sprites | As a launcher user, I see the selected session's character as a 4 to 6 line sprite in the right pane, with a distinct pose for each state. | must-have | 1 |
| Action frames | As a launcher user, I see more store and free frames for Hamu and more hatch frames for Piyo. | should-have | 1 |

## Waves

| Wave | Features Included | Ships When |
|------|-------------------|------------|
| 1 | All six features | The model tests pass, the docs match, the images show the new frames and sprites, and CI is green |

## Target Architecture

### Components

| Component | Type | New or Existing | Responsibility |
|-----------|------|-----------------|---------------|
| tui | component-pack | existing | Frame lists, idle actions, transitions, row offsets, sprites, and the sprite pane. |

### Data Ownership

| Data Store | Owner Component | Shared With |
|------------|----------------|-------------|
| none | none | none |

### Integration Points

| From | To | Method | Contract |
|------|-----|--------|----------|
| none | none | none | `tui.Backend` does not change. |

## Stack

| Concern | Decision |
|---------|----------|
| Language | Go 1.27 |
| Runtime | none |
| Framework | Bubble Tea v2 |
| Frontend | none |
| Database | none |
| ORM | none |
| Testing | `go test` |
| IaC | none |
| Cloud | none |
| Compute | none |
| CI | GitHub Actions |
| Build target | local |

## Scope Boundaries

### In Scope
- More frames in each loop of Mochi (happy, sleepy, dizzy, exited), Hamu, Piyo, and the wave.
- Idle actions, picked at random from a small set.
- Transition frames on a status change.
- A frame offset for each session row.
- Multi-line sprites for every character state, shown in the right pane above the selected session's details.
- `freeze` images of the new frames and sprites.

### Out of Scope
- A new character, or a character for each project.
- Colour changes (step 4).
- Any change to `tui.Backend`.

### Deferred
- Nothing deferred.

## Non-Functional Requirements

| NFR | Target | Measurement |
|-----|--------|-------------|
| Frame width | Every frame of a loop has the column width of its first frame, as `go-runewidth` measures it | `go test ./src/tui` |
| Sprite shape | Every line of every sprite frame has one column width, and every frame of a sprite has the same number of lines | `go test ./src/tui` |

## Constraints and Assumptions

### Constraints
- `tui` imports no other component of the repo.
- No package `init` queries the terminal.
- `ccl motion off` stops every animation and every timer.
- The sprite hides below 24 rows or 80 columns.

### Assumptions
- Terminal and the `freeze` font draw the glyphs that the sprites use. If one draws as a box, the step passes a `--font.file` or notes the gap in the PR.

## Scenario Paths

**Happy path:** The human opens `ccl` with two running sessions. Each row blinks and bounces on its own offset. The right pane shows the sprite of the selected session above its details. A session starts waiting, and Mochi falls asleep.

> The model tracks each session's last status and plays a short transition when it changes.

**First-run path:** With no session, the right pane shows no sprite and the layout stays the same.

> A sprite needs a selected session.

**Error / sad path:** A session in an error state shows the dizzy Mochi sprite. A terminal below 24 rows or 80 columns shows no sprite and keeps the one-line faces.

> The sprite is a view detail and never blocks an action.

**Cross-session continuity:** The TUI holds no animation state across runs. Each start begins at the first frame, and `ccl motion off` keeps every face on its first frame.

> The step writes no data.

## Acceptance Criteria

- [ ] Every frame of every character has the column width of its first frame, as `go-runewidth` measures it.
- [ ] A model test sends a status change and sees the transition frames in order.
- [ ] Every line of every sprite frame has the same column width, and every frame of a sprite has the same number of lines.
- [ ] A model test selects a session and sees its sprite in the right pane, and sees no sprite below 24 rows.
- [ ] Each session row animates on its own frame offset.
- [ ] `ccl motion off` still stops every animation.
- [ ] `freeze` images show the new frames of each character and each sprite.
