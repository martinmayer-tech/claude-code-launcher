# Execution Plan - More animation for the TUI characters

> Every requirement traces to a user story or acceptance criterion.

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000079-tui-character-per-project
**Version:** 0.23.0
**Status:** active

## Active Skills

| Skill | Scope | Purpose |
|-------|-------|---------|
| none | plan | No capability skill applies. |

## Functional Requirements Directory

| File | Requirement |
|------|------------|
| [req-001-richer-loops.md](requirements/req-001-richer-loops.md) | Each loop gains frames and keeps one width. |
| [req-002-idle-actions-and-row-offsets.md](requirements/req-002-idle-actions-and-row-offsets.md) | A running row plays a random idle action and each row has its own offset. |
| [req-003-status-transitions.md](requirements/req-003-status-transitions.md) | A status change plays a transition on the row. |
| [req-004-sprites.md](requirements/req-004-sprites.md) | Each state has a multi-line sprite with its own pose. |
| [req-005-sprite-pane.md](requirements/req-005-sprite-pane.md) | The right pane shows the selected session's sprite. |

## Non-Functional Requirements

| ID | Category | Requirement | Target | Measurement |
|----|----------|------------|--------|-------------|
| NFR-001 | Quality | Every face frame has one width, and every sprite line and frame has one shape | 0 mismatches | `go test ./src/tui` |
| NFR-002 | Quality | Coverage holds | At least 80% of statements across the repo | `scripts/coverage-gate.sh 80` |
| NFR-003 | Behaviour | Motion off starts no timer | 0 timers | `go test ./src/tui` |

## API Summary

The feature adds no HTTP API, no command, and no `Backend` call.

| Interface | Description | Feature |
|-----------|-------------|---------|
| none | The step changes views only. | none |

## Data Model Summary

The feature changes no data.

| Entity | Owner Component | Key Fields | Relationships |
|--------|----------------|------------|--------------|
| none | none | none | none |

## Component Interactions

```mermaid
flowchart LR
    Model[tui model] -->|status, beat, transition| Chars[tui characters]
    Chars -->|face and sprite| View[tui view and layout]
```

## ADR decisions

No ADR applies. The step adds no library, changes no data ownership, and keeps the stack. It follows ADR-0000029, which sets frame lists and on-demand timers.

## Test impact

| Cause | Test | Unit |
|-------|------|------|
| Backlog entry id 0000074 | none found | U-chars |
| Frame lists change | `src/tui/characters_test.go` reads the frames of Mochi, Hamu, Piyo, and the wave by index. Update each assertion. | U-chars |
| Blink and burst | `src/tui/characters_test.go` `TestReq002HappyMochiBlinksForOneTick` and `TestReq002OnlyTheBlinkTimerRunsForARunningSession` read the blink | U-model |
| Right pane lines | `src/tui/model_test.go` and `src/tui/projects_test.go` read the right pane and the row geometry | U-model |
| Capture states | `src/tui/capture_test.go` `captureStates` gains the new frames and the sprite | U-images |
| Doc trace tests | `src/cli/docs_repos_removed_test.go` scans living docs for repo traces | U-docs |
| Skill count, skill-text budget, size cap, workflow edit | none found | none |

## Branch-point reads

| File | Commit read | Unit |
|------|-------------|------|
| src/tui/characters.go | 2b95a60 (local) | U-chars |
| src/tui/characters_test.go | 2b95a60 (local) | U-chars |
| src/tui/sprites.go | new | U-chars |
| src/tui/model.go | b70adfb (local) | U-model |
| src/tui/view.go | b70adfb (local) | U-model |
| src/tui/layout.go | b70adfb (local) | U-model |
| src/tui/model_test.go | b70adfb (local) | U-model |
| src/tui/capture_test.go | b70adfb (local) | U-images |
| src/tui/component.yml | b70adfb (local) | U-docs |
| docs/user-guide.md | b70adfb (local) | U-docs |

## Concurrency plan

| Unit | Depends on | Writes | Batch | Sequential reason | Shared resources |
|------|-----------|--------|-------|-------------------|------------------|
| U-chars | none | `src/tui/characters.go`, `src/tui/sprites.go`, `src/tui/characters_test.go`, `src/tui/sprites_test.go` | 1 | One package holds every unit, and the later units read its poses | none |
| U-model | U-chars | `src/tui/model.go`, `src/tui/view.go`, `src/tui/layout.go`, `src/tui/*_test.go` | 2 | Reads the poses that batch 1 writes | none |
| U-images | U-model | `plan/current/screenshots/*`, `src/tui/capture_test.go` | 3 | Renders the finished screens | none |
| U-docs | U-model | `src/tui/docs/*`, `src/tui/component.yml`, `docs/user-guide.md`, `plan/changelog/*` | 3 | Describes the finished code | none |

## Assumptions

| ID | Assumption | Impact if Wrong |
|----|-----------|----------------|
| A-001 | A screen of 24 rows and 80 columns holds the sprite and the lists | The sprite pushes a session row off the screen |
| A-002 | Terminal draws the glyphs that the existing faces use | A sprite shows a box |

## Open Questions

None.
