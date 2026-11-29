# Execution Plan - TUI on Bubble Tea v2 with no start-up delay

> Every requirement traces to a user story or acceptance criterion.

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000065-tui-bubbletea-v2
**Version:** 0.20.0
**Status:** active

## Active Skills

| Skill | Scope | Purpose |
|-------|-------|---------|
| none | plan | No capability skill applies. |

## Functional Requirements Directory

| File | Requirement |
|------|------------|
| [req-001-no-startup-query.md](requirements/req-001-no-startup-query.md) | No ccl command waits on a terminal query at start-up. |
| [req-002-same-look.md](requirements/req-002-same-look.md) | The TUI keeps its layout, keys, and test assertions. |
| [req-003-image-evidence.md](requirements/req-003-image-evidence.md) | Each TUI state has a before and an after image. |

## Non-Functional Requirements

| ID | Category | Requirement | Target | Measurement |
|----|----------|------------|--------|-------------|
| NFR-001 | Performance | Start-up has no terminal wait | `ccl --help` finishes in under 0.5 seconds in a silent pseudo terminal | A Python `pty` timing run |
| NFR-002 | Quality | Coverage holds | At least 80% of statements across the repo | `scripts/coverage-gate.sh 80` |
| NFR-003 | Security | No known vulnerability in the new modules | `govulncheck ./...` reports none | CI |

## API Summary

The feature adds no HTTP API and no command. The `tui.Run` signature stays.

| Command | Description | Feature |
|---------|-------------|---------|
| `ccl tui` | Starts the TUI. Starts `ccl-tui` only in the fallback. | v2 port |

## Data Model Summary

The feature owns no data.

| Entity | Owner Component | Key Fields | Relationships |
|--------|----------------|------------|--------------|
| none | none | none | none |

## Component Interactions

```mermaid
flowchart LR
    Run[cli.Run] -->|ccl tui| Tui[tui.Run on v2]
    Run -->|other commands| Cmd[command]
```

## Test impact

| Cause | Test | Unit |
|-------|------|------|
| Backlog entry id 0000060 | none found | U-docs |
| New test file | repo-wide style test `test-0000164-req-008` does not scan Go tests | U-tui |
| Model tests on the v1 API | `src/tui/model_test.go` and `src/tui/characters_test.go` import `bubbletea` | U-tui |
| Import path check | `src/cli/tui_test.go` calls `tui.Run` | U-tui |
| Doc trace tests | `src/cli/docs_repos_removed_test.go` scans living docs for repo traces | U-docs |
| Skill count, skill-text budget, size cap, workflow edit | none found | none |

## Branch-point reads

| File | Commit read | Unit |
|------|-------------|------|
| src/tui/model.go | 47d0003 | U-tui |
| src/tui/view.go | 47d0003 | U-tui |
| src/tui/keys.go | 47d0003 | U-tui |
| src/tui/run.go | 47d0003 | U-tui |
| src/tui/characters.go | 47d0003 | U-tui |
| src/tui/model_test.go | 47d0003 | U-tui |
| src/tui/characters_test.go | 47d0003 | U-tui |
| go.mod | 47d0003 | U-tui |
| src/tui/component.yml | ee22f29 | U-docs |
| src/tui/docs/quirks.md | 47d0003 | U-docs |
| THIRD_PARTY_LICENSES.md | 47d0003 | U-docs |
| product.yml | 43d1dc5 | U-docs |

## Concurrency plan

| Unit | Depends on | Writes | Batch | Sequential reason | Shared resources |
|------|-----------|--------|-------|-------------------|------------------|
| U-before | none | `plan/current/screenshots/before-*` | 1 | The images need the v1 code, so they come first | none |
| U-tui | U-before | `src/tui/*.go`, `go.mod`, `go.sum`, `plan/current/screenshots/after-*` | 2 | One package and one module file | `go.mod` |
| U-docs | U-tui | `src/tui/docs/*`, `src/tui/component.yml`, `docs/*`, `THIRD_PARTY_LICENSES.md`, `product.yml` | 3 | Describes the finished code | none |

## Assumptions

| ID | Assumption | Impact if Wrong |
|----|-----------|----------------|
| A-001 | The `charm.land` modules resolve through the Go module proxy | The step stops with a `Blocked:` line |
| A-002 | v2 does not query the terminal in package `init` | The fallback binary applies |

## Open Questions

None.
