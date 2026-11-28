# Execution Plan - Animated kawaii characters in the TUI

> Every requirement traces to a user story or acceptance criterion.

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000055-tui-animated-characters
**Version:** 0.17.0
**Status:** active

## Active Skills

| Skill | Scope | Purpose |
|-------|-------|---------|
| none | plan | No capability skill applies. |

## Functional Requirements Directory

| File | Requirement |
|------|------------|
| [req-001-cast.md](requirements/req-001-cast.md) | Each session row shows the character that matches its status. |
| [req-002-animation.md](requirements/req-002-animation.md) | Ticks advance the frames, and a timer runs only while a character animates. |
| [req-003-no-motion.md](requirements/req-003-no-motion.md) | `--no-motion` and the setting show static faces and start no timer. |
| [req-004-width.md](requirements/req-004-width.md) | Every frame of a character has one column width. |
| [req-005-motion-setting.md](requirements/req-005-motion-setting.md) | The projects store keeps the motion file, and `ccl motion` changes it. |

## Non-Functional Requirements

| ID | Category | Requirement | Target | Measurement |
|----|----------|------------|--------|-------------|
| NFR-001 | Quality | Coverage holds | At least 80% of statements across the repo | `scripts/coverage-gate.sh 80` |
| NFR-002 | Performance | Idle cost | With no animating character, the model schedules no animation tick | A model test counts scheduled timers |
| NFR-003 | Security | No new module | `go.mod` gains no module. `go-runewidth` moves from indirect to direct. | `govulncheck ./...` in CI |

## API Summary

The feature adds no HTTP API. It adds one subcommand, one flag, and one parameter of `tui.Run`.

| Command | Description | Feature |
|---------|-------------|---------|
| `ccl motion [on\|off]` | Print or set the motion setting | motion setting |
| `ccl tui --no-motion` | Open the TUI with static faces | motion off |
| `ccl --no-motion` | Open the TUI with static faces | motion off |

## Data Model Summary

| Entity | Owner Component | Key Fields | Relationships |
|--------|----------------|------------|--------------|
| Motion setting | projects | `on` or `off` in `motion` beside `projects/` | read by cli, passed to tui |

## Component Interactions

```mermaid
flowchart LR
    CLI[cli] -->|Store.Motion| P[projects]
    CLI -->|tui.Run with motion| T[tui]
    T -->|Backend| CLI
```

## Test impact

| Cause | Test | Unit |
|-------|------|------|
| Backlog entry id 0000048 | none found | U-docs |
| New test file | repo-wide style test `test-0000164-req-008` does not scan Go tests | U-tui |
| Reference file edit | none found | U-docs |
| Go module list | `src/cli/gates_test.go` allows only approved direct requires | U-tui |
| Licence list | `src/cli/licence_test.go` compares `THIRD_PARTY_LICENSES.md` with `go list -deps` | U-tui |
| Help text and command list | `src/cli/guide_test.go` and `src/cli/cli_test.go` read the help output | U-cli |
| Doc trace tests | `src/cli/docs_repos_removed_test.go` scans living docs for repo traces | U-docs |
| Skill count, skill-text budget, size cap, workflow edit | none found | none |

## Branch-point reads

| File | Commit read | Unit |
|------|-------------|------|
| src/tui/model.go | 0186897 | U-tui |
| src/tui/view.go | 0186897 | U-tui |
| src/tui/run.go | 0186897 | U-tui |
| src/tui/model_test.go | 0186897 | U-tui |
| src/tui/characters.go | new | U-tui |
| go.mod | 0186897 | U-tui |
| src/cli/gates_test.go | 0186897 | U-tui |
| src/projects/store.go | 3341edc | U-projects |
| src/projects/store_test.go | e0af595 | U-projects |
| src/cli/tui.go | 0186897 | U-cli |
| src/cli/cli.go | 0186897 | U-cli |
| src/cli/tui_test.go | 0186897 | U-cli |
| src/cli/motion.go | new | U-cli |
| docs/user-guide.md | 0186897 | U-docs |
| docs/component-registry.md | 0186897 | U-docs |
| docs/architecture-overview.md | 0186897 | U-docs |
| docs/decisions-index.md | 0186897 | U-docs |
| product.yml | 0186897 | U-docs |

## Concurrency plan

| Unit | Depends on | Writes | Batch | Sequential reason | Shared resources |
|------|-----------|--------|-------|-------------------|------------------|
| U-projects | none | `src/projects/store.go`, `src/projects/store_test.go` | 1 | The cli unit calls its API | none |
| U-tui | none | `src/tui/*.go`, `go.mod`, `src/cli/gates_test.go` | 1 | none | `go.mod` |
| U-cli | U-projects, U-tui | `src/cli/tui.go`, `src/cli/cli.go`, `src/cli/motion.go`, `src/cli/tui_test.go` | 2 | Calls both APIs | none |
| U-docs | U-projects, U-tui, U-cli | `src/*/docs/*`, `src/*/component.yml`, `docs/*`, `product.yml` | 3 | Describes the finished code | none |

## Assumptions

| ID | Assumption | Impact if Wrong |
|----|-----------|----------------|
| A-001 | Terminal.app draws each glyph at the width that `go-runewidth` reports | A row shifts by one column |
| A-002 | The registry keeps an exited session after a close | The ghost row carries the wave |

## Open Questions

None.
