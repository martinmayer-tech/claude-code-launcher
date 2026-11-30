# Execution Plan - A more colourful TUI

> Every requirement traces to a user story or acceptance criterion.

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000080-colourful-tui
**Version:** 0.24.0
**Status:** active

## Active Skills

| Skill | Scope | Purpose |
|-------|-------|---------|
| none | plan | No capability skill applies. |

## Functional Requirements Directory

| File | Requirement |
|------|------------|
| [req-001-palette.md](requirements/req-001-palette.md) | One theme file holds every colour in a dark and a light variant. |
| [req-002-header.md](requirements/req-002-header.md) | The first line shows the version and the counts. |
| [req-003-focus-and-selection.md](requirements/req-003-focus-and-selection.md) | The focused pane has an accent border, and the selected row has a bar. |
| [req-004-status-badges.md](requirements/req-004-status-badges.md) | Each status draws as a coloured badge. |
| [req-005-coloured-footer.md](requirements/req-005-coloured-footer.md) | The footer draws key names in the accent colour. |
| [req-006-no-color.md](requirements/req-006-no-color.md) | `NO_COLOR` gives plain output with the same layout. |
| [req-007-background-request.md](requirements/req-007-background-request.md) | The TUI asks for the background colour after it starts. |

## Non-Functional Requirements

| ID | Category | Requirement | Target | Measurement |
|----|----------|------------|--------|-------------|
| NFR-001 | Performance | `ccl --help` finishes fast in a silent pseudo terminal | Under 0.5 seconds | A Python `pty` timing run |
| NFR-002 | Quality | Coverage holds | At least 80% of statements across the repo | `scripts/coverage-gate.sh 80` |
| NFR-003 | Behaviour | Motion off starts no timer | 0 timers | `go test ./src/tui` |

## API Summary

The feature adds no HTTP API, no command, and no `Backend` call. `tui.Run` gains a version argument.

| Interface | Description | Feature |
|-----------|-------------|---------|
| `tui.Run(b, in, out, motion, version)` | The cli component passes its version string. | this feature |

## Data Model Summary

The feature changes no data.

| Entity | Owner Component | Key Fields | Relationships |
|--------|----------------|------------|--------------|
| none | none | none | none |

## Component Interactions

```mermaid
flowchart LR
    Cli[cli] -->|version| Run[tui.Run]
    Run --> Model[tui model]
    Model -->|dark, plain| Theme[tui theme]
    Theme -->|styles| View[tui view and layout]
```

## ADR decisions

No ADR applies. The step adds no library, changes no data ownership, and keeps the stack. It follows ADR-0000029, which sets frame lists and on-demand timers.

## Test impact

| Cause | Test | Unit |
|-------|------|------|
| Backlog entry id 0000075 | none found | U-views |
| `tui.Run` gains an argument | `src/tui/model_test.go` calls `Run` with four arguments in two tests | U-views |
| The screen gains a header | `src/tui/model_test.go`, `src/tui/projects_test.go`, and `src/tui/animation_test.go` read the screen text and the row geometry | U-views |
| Characters become tones | `src/tui/characters_test.go` reads `style` of each character | U-theme |
| Capture states | `src/tui/capture_test.go` `captureStates` gains the light variant | U-images |
| Doc trace tests | `src/cli/docs_repos_removed_test.go` scans living docs for repo traces | U-docs |
| Skill count, skill-text budget, size cap, workflow edit | none found | none |

## Branch-point reads

| File | Commit read | Unit |
|------|-------------|------|
| src/tui/theme.go | new | U-theme |
| src/tui/characters.go | e7e59f9 (local) | U-theme |
| src/tui/characters_test.go | e7e59f9 (local) | U-theme |
| src/tui/model.go | e7e59f9 (local) | U-views |
| src/tui/view.go | e7e59f9 (local) | U-views |
| src/tui/layout.go | e7e59f9 (local) | U-views |
| src/tui/run.go | e7e59f9 (local) | U-views |
| src/tui/model_test.go | b70adfb (local) | U-views |
| src/cli/tui.go | 47d0003 (local) | U-views |
| src/tui/capture_test.go | e7e59f9 (local) | U-images |
| src/tui/component.yml | e7e59f9 (local) | U-docs |
| src/cli/component.yml | b70adfb (local) | U-docs |
| docs/user-guide.md | e7e59f9 (local) | U-docs |
| src/tui/docs/interface-contract.md | e7e59f9 (local) | U-docs |

## Concurrency plan

| Unit | Depends on | Writes | Batch | Sequential reason | Shared resources |
|------|-----------|--------|-------|-------------------|------------------|
| U-theme | none | `src/tui/theme.go`, `src/tui/theme_test.go`, `src/tui/characters.go`, `src/tui/characters_test.go` | 1 | One package holds every unit, and the later units read the theme | none |
| U-views | U-theme | `src/tui/model.go`, `src/tui/view.go`, `src/tui/layout.go`, `src/tui/run.go`, `src/tui/*_test.go`, `src/cli/tui.go` | 2 | Reads the theme that batch 1 writes | none |
| U-images | U-views | `plan/current/screenshots/*`, `src/tui/capture_test.go` | 3 | Renders the finished screens | none |
| U-docs | U-views | `src/tui/docs/*`, `src/tui/component.yml`, `src/cli/component.yml`, `docs/*`, `plan/changelog/*` | 3 | Describes the finished code | none |

## Assumptions

| ID | Assumption | Impact if Wrong |
|----|-----------|----------------|
| A-001 | Terminal answers the background colour request | The TUI keeps the dark palette on a light terminal |
| A-002 | A background colour shows as a bar in Terminal | The selected row keeps only its `> ` marker |

## Open Questions

None.
