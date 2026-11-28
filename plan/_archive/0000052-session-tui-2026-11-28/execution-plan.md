# Execution Plan - TUI to control sessions

> Every requirement traces to a user story or acceptance criterion.

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000052-session-tui
**Version:** 0.16.0
**Status:** active

## Active Skills

| Skill | Scope | Purpose |
|-------|-------|---------|
| none | plan | No capability skill applies. |

## Functional Requirements Directory

| File | Requirement |
|------|------------|
| [req-001-lists.md](requirements/req-001-lists.md) | The model lists projects with their setting and sessions with their status. |
| [req-002-open-and-resume.md](requirements/req-002-open-and-resume.md) | The model opens a session and resumes a past one through the backend. |
| [req-003-close.md](requirements/req-003-close.md) | The model closes the selected session after a second key press. |
| [req-004-snapshot-restore.md](requirements/req-004-snapshot-restore.md) | The model runs snapshot and restore through the backend. |
| [req-005-start.md](requirements/req-005-start.md) | `ccl` with no arguments on a terminal, and `ccl tui`, start the TUI. |
| [req-006-refresh.md](requirements/req-006-refresh.md) | The model reloads the sessions every 2 seconds. |
| [req-007-licence-file.md](requirements/req-007-licence-file.md) | The repo lists each linked module and its licence. |

## Non-Functional Requirements

| ID | Category | Requirement | Target | Measurement |
|----|----------|------------|--------|-------------|
| NFR-001 | Quality | Coverage holds | At least 80% of statements across the repo | `scripts/coverage-gate.sh 80` |
| NFR-002 | Security | Pinned dependencies | `go.mod` pins `bubbletea` v1.3.10, `lipgloss` v1.1.0, and `bubbles` v1.0.0 | `govulncheck ./...` in CI |
| NFR-003 | Performance | The refresh interval | 2 seconds | A model test reads the tick interval |

## API Summary

The feature adds no HTTP API. It adds one subcommand and one Go interface.

| Command | Description | Feature |
|---------|-------------|---------|
| `ccl tui` | Open the TUI | start from ccl |
| `ccl` (no arguments, terminal) | Open the TUI | start from ccl |

## Data Model Summary

The feature adds no data. The `tui` component owns none.

| Entity | Owner Component | Key Fields | Relationships |
|--------|----------------|------------|--------------|
| Project | projects | name, path, remoteControl | read through the backend |
| Session entry | registry | name, repoPath, status, remoteControl | read through the backend |

## Component Interactions

```mermaid
flowchart LR
    CLI[cli] -->|tui.Run| T[tui]
    T -->|Backend| CLI
    CLI -->|Go call| P[projects]
    CLI -->|Go call| G[registry]
    CLI -->|Go call| S[sessions]
    CLI -->|Go call| R[resume]
    CLI -->|Go call| L[lifecycle]
```

## Test impact

| Cause | Test | Unit |
|-------|------|------|
| Backlog entry id 0000044 | none found | U-docs |
| New test file | repo-wide style test `test-0000164-req-008` does not scan Go tests | U-tui |
| Reference file edit | none found | U-docs |
| Fixture-pinned line | `src/cli/guide_test.go` and `src/cli/cli_test.go` read help text and the no-argument path | U-cli |
| Doc trace tests | `src/cli/docs_repos_removed_test.go` scans living docs for repo traces | U-docs |
| Skill count, skill-text budget, size cap, workflow edit | none found | none |

## Branch-point reads

| File | Commit read | Unit |
|------|-------------|------|
| src/cli/cli.go | 6d42d35 | U-cli |
| src/cli/open.go | c6e4d85 | U-cli |
| src/cli/resume.go | c6e4d85 | U-cli |
| src/cli/close.go | 3c4e4d8 | U-cli |
| src/cli/snapshot.go | 3341edc | U-cli |
| src/cli/restore.go | 6d42d35 | U-cli |
| src/cli/list.go | 3341edc | U-cli |
| src/cli/cli_test.go | 3c4e4d8 | U-cli |
| src/cli/guide_test.go | 6d42d35 | U-cli |
| src/cli/component.yml | c6e4d85 | U-docs |
| go.mod | 6d42d35 | U-tui |
| docs/user-guide.md | c6e4d85 | U-docs |
| docs/component-registry.md | c6e4d85 | U-docs |
| docs/dependency-graph.md | c6e4d85 | U-docs |
| docs/architecture-overview.md | c6e4d85 | U-docs |
| docs/decisions-index.md | c6e4d85 | U-docs |
| product.yml | c6e4d85 | U-docs |
| src/tui/ | new | U-tui |
| THIRD_PARTY_LICENSES.md | new | U-licence |

## Concurrency plan

| Unit | Depends on | Writes | Batch | Sequential reason | Shared resources |
|------|-----------|--------|-------|-------------------|------------------|
| U-tui | none | `src/tui/*.go`, `go.mod`, `go.sum` | 1 | Adds the modules that later units import | `go.mod` |
| U-cli | U-tui | `src/cli/tui.go`, `src/cli/cli.go`, `src/cli/tui_test.go`, `src/cli/cli_test.go` | 2 | Calls the `tui` API | none |
| U-licence | U-cli | `THIRD_PARTY_LICENSES.md`, `src/cli/licence_test.go` | 3 | Needs the final linked module list | none |
| U-docs | U-tui, U-cli, U-licence | `src/*/docs/*`, `src/*/component.yml`, `docs/*`, `product.yml` | 4 | Describes the finished code | none |

## Assumptions

| ID | Assumption | Impact if Wrong |
|----|-----------|----------------|
| A-001 | Standard output is a terminal when the human runs `ccl` alone | The program prints help instead of the TUI |
| A-002 | A fake `Backend` models every call the TUI makes | A real call differs from the fake |

## Open Questions

None.
