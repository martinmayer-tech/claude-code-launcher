# Execution Plan - Hub supervisor stops after failed starts

> Every requirement traces to a user story.

**Skill:** [plan](../skills/ravintio-plan/SKILL.md)
**Feature:** 0000039-hub-supervisor-stops
**Version:** 0.12.3
**Status:** active

## Active Skills

| Skill | Scope | Purpose |
|-------|-------|---------|
| None | plan | No capability skills. |

## Functional Requirements Directory

| File | Requirement |
|------|------------|
| [req-001-stopped-state.md](requirements/req-001-stopped-state.md) | The supervisor writes the stopped state after 3 failed starts and opens nothing |
| [req-002-clear-on-start.md](requirements/req-002-clear-on-start.md) | `ccl hub start` clears the stopped state |
| [req-003-failed-start-closes-window.md](requirements/req-003-failed-start-closes-window.md) | A failed start closes the window it opened |
| [req-004-report-stopped.md](requirements/req-004-report-stopped.md) | `ccl hub ensure` prints the stopped state and the fix |

## Non-Functional Requirements

| ID | Category | Requirement | Target | Measurement |
|----|----------|------------|--------|-------------|
| NFR-001 | Bounded windows | A hub that never starts opens at most 3 windows | 3 windows over 2 hours | `go test ./src/hub/...` with an injected clock |

## API Summary

No HTTP API. `hub` gains `StateStopped`, `ActionStopped`, and `ClearStopped(dir string) error`.

## Data Model Summary

`hub-health.json` gains the `state` value `stopped`. Schema version stays 1. See ADR-0000022.

## Component Interactions

```mermaid
flowchart LR
    A[cli ensure] -->|Ensure| B[hub Supervisor]
    B -->|Start| C[hub Starter]
    C -->|Open, List, Close| D[terminal]
    B -->|write| E[hub-health.json]
    F[cli start] -->|ClearStopped| E
```

## Test impact

| Cause | Test | Unit |
|-------|------|------|
| Backlog entry id 0000040 | none found | U1 |
| Reference file edit | none found | U1 |
| Fixture-pinned line | none found | U1 |
| New test file | none found | U1 |
| Existing tests of the unhealthy path | `src/hub/supervisor_test.go` | U1 |

## Branch-point reads

| File | Commit read | Unit |
|------|-------------|------|
| `src/hub/supervisor.go`, `src/hub/health.go`, `src/hub/start.go` | e4cf198 | U1 |
| `src/hub/supervisor_test.go`, `src/hub/start_test.go`, `src/cli/hub.go`, `src/cli/hub_test.go` | e4cf198 | U1 |
| `src/hub/docs/`, `src/hub/component.yml` | e4cf198 | U2 |

## Concurrency plan

| Unit | Depends on | Writes | Batch | Sequential reason | Shared resources |
|------|-----------|--------|-------|-------------------|------------------|
| U1 | none | `src/hub/*.go`, `src/cli/hub.go`, the hub and cli tests | 1 | One change set. The state, the clear, and the report share the new constants. | none |
| U2 | U1 | `src/hub/docs/`, `src/hub/component.yml`, `docs/` | 2 | The docs describe the final code. | none |

## Assumptions

| ID | Assumption | Impact if Wrong |
|----|-----------|----------------|
| A-001 | A window that a failed `Open` leaves shows in `List` with a `ccl:hub:` title. | The close finds nothing and the window stays. |

## Open Questions

None.
