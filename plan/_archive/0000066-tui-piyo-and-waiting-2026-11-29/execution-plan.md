# Execution Plan - Piyo and a waiting state in the TUI

> Every requirement traces to a user story or acceptance criterion.

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000066-tui-piyo-and-waiting
**Version:** 0.20.0
**Status:** active

## Active Skills

| Skill | Scope | Purpose |
|-------|-------|---------|
| none | plan | No capability skill applies. |

## Functional Requirements Directory

| File | Requirement |
|------|------------|
| [req-001-update-key-and-piyo.md](requirements/req-001-update-key-and-piyo.md) | Key `u` starts the update, and Piyo plays. |
| [req-002-waiting-status.md](requirements/req-002-waiting-status.md) | The registry reports `waiting`, and the TUI draws it. |
| [req-003-snapshot-keeps-waiting.md](requirements/req-003-snapshot-keeps-waiting.md) | A snapshot keeps a waiting session. |

## Non-Functional Requirements

| ID | Category | Requirement | Target | Measurement |
|----|----------|------------|--------|-------------|
| NFR-001 | Performance | The refresh stays cheap | One directory read of the session files in each 2-second refresh | A test with a fake reader counts reads |
| NFR-002 | Quality | Coverage holds | At least 80% of statements across the repo | `scripts/coverage-gate.sh 80` |
| NFR-003 | Security | The reader exposes no extra data | The reader decodes `sessionId` and `status` only | A test with a file that holds other keys |

## API Summary

The feature adds no HTTP API and no command. `Backend` gains two methods, and `registry` gains `StatusWaiting`, `Status.Live()`, and a session-state reader.

| Command | Description | Feature |
|---------|-------------|---------|
| `ccl tui` key `u` | Starts `ccl update` after a confirmation | REQ-001 |

## Data Model Summary

The feature adds one value to an existing field.

| Entity | Owner Component | Key Fields | Relationships |
|--------|----------------|------------|--------------|
| sessions.json entry | registry | `status` gains `waiting` | none |

## Component Interactions

```mermaid
flowchart LR
    Tui[tui model] -->|Update, UpdateStatus| Cli[cli backend]
    Cli -->|Start, ReadStatus| Life[lifecycle]
    Tui -->|Sessions| Cli
    Cli -->|Reconcile| Reg[registry]
    Reg -->|read only| Files[Claude Code session files]
```

## Test impact

| Cause | Test | Unit |
|-------|------|------|
| Backlog entry id 0000061 | none found | U-docs |
| New test file | repo-wide style test `test-0000164-req-008` does not scan Go tests | U-registry |
| Fake backends | `src/tui/model_test.go` and `src/cli/tui_test.go` implement `Backend` and need the two new methods | U-tui |
| Status checks | `src/lifecycle/job_test.go` builds entries with `StatusRunning` | U-registry |
| Character cast | `src/tui/characters_test.go` loops over `cast()` and pins faces | U-tui |
| Doc trace tests | `src/cli/docs_repos_removed_test.go` scans living docs for repo traces | U-docs |
| Skill count, skill-text budget, size cap, workflow edit | none found | none |

## Branch-point reads

| File | Commit read | Unit |
|------|-------------|------|
| src/registry/registry.go | ee22f29 | U-registry |
| src/registry/reconcile.go | 6d42d35 | U-registry |
| src/registry/reconcile_test.go | 6d42d35 | U-registry |
| src/lifecycle/job.go | ee22f29 | U-registry |
| src/lifecycle/job_test.go | ee22f29 | U-registry |
| src/tui/backend.go | f9b6860 | U-tui |
| src/tui/model.go | 30d99e7 | U-tui |
| src/tui/view.go | 30d99e7 | U-tui |
| src/tui/keys.go | 30d99e7 | U-tui |
| src/tui/characters.go | 30d99e7 | U-tui |
| src/tui/model_test.go | 30d99e7 | U-tui |
| src/tui/characters_test.go | 30d99e7 | U-tui |
| src/cli/tui_backend.go | f9b6860 | U-tui |
| src/cli/tui_test.go | ee22f29 | U-tui |
| src/registry/component.yml | none read, edited in U-docs | U-docs |
| src/tui/component.yml | none read, edited in U-docs | U-docs |
| docs/user-guide.md | none read, edited in U-docs | U-docs |

## Concurrency plan

| Unit | Depends on | Writes | Batch | Sequential reason | Shared resources |
|------|-----------|--------|-------|-------------------|------------------|
| U-registry | none | `src/registry/*.go`, `src/lifecycle/job.go`, `src/lifecycle/job_test.go` | 1 | none | none |
| U-tui | none | `src/tui/*.go`, `src/cli/tui_backend.go`, `src/cli/tui_test.go` | 1 | none | none |
| U-docs | U-registry, U-tui | `src/*/docs/*`, `src/*/component.yml`, `docs/*`, `product.yml`, `plan/current/screenshots/*` | 2 | Describes the finished code and renders its images | none |

## Assumptions

| ID | Assumption | Impact if Wrong |
|----|-----------|----------------|
| A-001 | The session file `sessionId` equals the id that `ccl` passes with `--session-id` | The status stays `running` |
| A-002 | Claude Code writes `status: "waiting"` while it waits for input | The status stays `running` |

## Open Questions

None.
