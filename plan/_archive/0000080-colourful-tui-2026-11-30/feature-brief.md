---
title: "Feature Brief - A more colourful TUI"
summary: "The TUI gets one palette with dark and light variants, a header, focus-aware borders, a highlight bar, status badges, and a coloured footer."
status: "approved"
version: "0.1.0"
---
# Feature Brief - A more colourful TUI

**Feature ID:** 0000080-colourful-tui

## Business Goal

The TUI draws grey borders and plain rows. Colour appears only on the pane headings, the characters, and the status line. The selected row shows a `>` marker, and each status is plain text. On 2026-11-30 the human asked for a more colourful and beautiful TUI. This step gives the TUI one palette, with a light and a dark variant, and applies it to every part of the screen.

## Features

| Feature | User Stories | Priority | Wave |
|---------|-------------|----------|------|
| Palette | As a launcher user, I see one consistent set of colours, in a dark or light variant that fits my terminal. | must-have | 1 |
| Header | As a launcher user, I see the version, the project count, and the running session count at the top. | must-have | 1 |
| Focus borders | As a launcher user, I see which pane has focus from its accent border. | must-have | 1 |
| Highlight bar | As a launcher user, I see the selected row as a full-width bar. | must-have | 1 |
| Status badges | As a launcher user, I read each session status from a coloured badge. | must-have | 1 |
| Coloured footer | As a launcher user, I see key names in the accent colour and their labels muted. | should-have | 1 |
| Plain output | As a launcher user with `NO_COLOR` set, I see no colour and the same layout. | must-have | 1 |

## Waves

| Wave | Features Included | Ships When |
|------|-------------------|------------|
| 1 | All seven features | The model tests pass, the docs match, the images show both variants, the help timing holds, and CI is green |

## Target Architecture

### Components

| Component | Type | New or Existing | Responsibility |
|-----------|------|-----------------|---------------|
| tui | component-pack | existing | The theme, the header, the borders, the highlight bar, the badges, the footer, and the `NO_COLOR` rule. |
| cli | component-pack | existing | Passes the version to `tui.Run`. |

### Data Ownership

| Data Store | Owner Component | Shared With |
|------------|----------------|-------------|
| none | none | none |

### Integration Points

| From | To | Method | Contract |
|------|-----|--------|----------|
| cli | tui | `tui.Run` gains a version argument | `src/tui/docs/interface-contract.md` |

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
- One theme file in `src/tui` that holds every colour, with a dark and a light variant.
- A header line with `ccl`, the version, and the counts of projects and running sessions.
- Rounded borders with an accent colour on the focused pane and a muted colour on the other.
- A full-width highlight bar on the selected row.
- Status badges for `running`, `waiting`, and `exited`.
- A footer with accent key names and muted labels.
- `NO_COLOR` support, and a background colour request after the TUI starts.
- `freeze` images of the dark and light variants.

### Out of Scope
- A new character, or a change to a character's frames.
- Any change to `tui.Backend`.
- A user setting for the palette.

### Deferred
- Nothing deferred.

## Non-Functional Requirements

| NFR | Target | Measurement |
|-----|--------|-------------|
| Start-up time | `ccl --help` finishes in under 0.5 seconds in a silent pseudo terminal | A pseudo terminal timing run |
| No terminal query at load | No package `init` queries the terminal | `go test ./src/tui` |

## Constraints and Assumptions

### Constraints
- `tui` imports no other component of the repo.
- The TUI asks for the background colour only after it starts, through Bubble Tea v2.
- With `NO_COLOR` set, the TUI draws no colour and keeps the layout.
- `ccl motion off` still stops every animation.

### Assumptions
- Terminal answers the background colour request. If it does not, the TUI keeps the dark palette.

## Scenario Paths

**Happy path:** The human opens `ccl` in a dark terminal. The header shows `ccl`, the version, and the counts. The focused pane has an accent border, the selected row has a highlight bar, and each status shows as a badge.

> The model holds a theme and rebuilds it when the background colour answer arrives.

**First-run path:** With no project, the header shows zero counts, and the panes keep their borders and empty-state text.

> The header needs no data beyond the two lists.

**Error / sad path:** With `NO_COLOR` set, the TUI draws no colour and keeps the layout. If the terminal never answers the background query, the dark palette stays.

> The model drops colour codes from the screen text, so a model test sees plain output.

**Cross-session continuity:** The TUI keeps no colour state across runs. Each start asks for the background colour once, after it starts.

> The step writes no data.

## Acceptance Criteria

- [ ] One theme file holds every colour, with a dark and a light variant.
- [ ] The header shows `ccl`, the version, the project count, and the running session count.
- [ ] The focused pane border takes the accent colour, and the other border takes the muted colour.
- [ ] The selected row shows a full-width highlight bar.
- [ ] A model test checks that each of `running`, `waiting`, and `exited` shows as a badge.
- [ ] The footer shows key names in the accent colour and labels muted.
- [ ] A model test checks that `NO_COLOR` gives output with no colour codes and the same layout.
- [ ] The TUI asks for the background colour after it starts, and no package `init` queries the terminal.
- [ ] `ccl --help` finishes in under 0.5 seconds in a silent pseudo terminal.
- [ ] `freeze` images show the dark and light variants.
