# Execution Plan - Hub reads the update status file

> Every requirement traces to a user story.

**Skill:** [plan](../skills/ravintio-plan/SKILL.md)
**Feature:** 0000037-hub-reads-update-status
**Version:** 0.12.2
**Status:** active

## Active Skills

| Skill | Scope | Purpose |
|-------|-------|---------|
| None | plan | No capability skills. |

## Functional Requirements Directory

| File | Requirement |
|------|------------|
| [req-001-shared-status-path.md](requirements/req-001-shared-status-path.md) | `lifecycle` exports `StatusPath` and `cli` uses it |
| [req-002-hub-shows-status.md](requirements/req-002-hub-shows-status.md) | `ccl hub start` prints the status that `lifecycle` wrote |
| [req-003-correct-docs.md](requirements/req-003-correct-docs.md) | The hub docs and manifest name `update.json` |

## Non-Functional Requirements

| ID | Category | Requirement | Target | Measurement |
|----|----------|------------|--------|-------------|
| NFR-001 | Correctness | A status that `lifecycle` wrote shows in `ccl hub start` | 1 of 1 fake-based test passes | `go test ./src/cli/...` |

## API Summary

No HTTP API. `lifecycle` gains one exported function, `StatusPath(dir string) string`.

## Data Model Summary

No change. `lifecycle` owns `update.json`. The hub reads it and never writes it.

## Component Interactions

```mermaid
flowchart LR
    A[cli hub.go] -->|StatusPath| B[lifecycle]
    A -->|StatusFile| C[hub Starter]
    C -->|read| D[update.json]
    B -->|write| D
```

## Test impact

| Cause | Test | Unit |
|-------|------|------|
| Backlog entry id 0000030 | none found | U1 |
| Reference file edit | none found | U1 |
| Fixture-pinned line | none found | U1 |
| New test file | none found | U1 |
| File name used by tests | `src/cli/hub_test.go`, `src/hub/start_test.go` | U1 |

## Branch-point reads

| File | Commit read | Unit |
|------|-------------|------|
| `src/cli/hub.go` | 6d42d35 (local) | U1 |
| `src/cli/hub_test.go` | 6d42d35 (local) | U1 |
| `src/lifecycle/status.go` | 6d42d35 (local) | U1 |
| `src/hub/start_test.go` | 6d42d35 (local) | U1 |
| `src/hub/docs/`, `src/hub/component.yml`, `src/lifecycle/docs/`, `src/lifecycle/component.yml` | 6d42d35 (local) | U2 |

## Concurrency plan

| Unit | Depends on | Writes | Batch | Sequential reason | Shared resources |
|------|-----------|--------|-------|-------------------|------------------|
| U1 | none | `src/lifecycle/status.go`, `src/cli/hub.go`, the cli, hub, and lifecycle tests | 1 | One change set. The wiring and the tests share the export. | none |
| U2 | U1 | `src/hub/docs/`, `src/lifecycle/docs/`, both `component.yml`, `docs/` | 2 | The docs describe the final code. | none |

## Assumptions

| ID | Assumption | Impact if Wrong |
|----|-----------|----------------|
| A-001 | `cli` and `hub` may import `lifecycle` with no import cycle. | The build fails. |

## Open Questions

None.
