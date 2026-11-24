# Execution Plan - Hub supervisor

> Every requirement traces to a user story or acceptance criterion.

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000022-hub-supervisor
**Version:** 0.11.0
**Status:** active

## Active Skills

| Skill | Scope | Purpose |
|-------|-------|---------|
| none | plan | No capability skill applies. |

## Functional Requirements Directory

Functional requirements live in `plan/current/requirements/`.

| File | Requirement |
|------|------------|
| [req-001-ensure-hub.md](requirements/req-001-ensure-hub.md) | `ccl hub ensure` reopens a missing hub |
| [req-002-backoff.md](requirements/req-002-backoff.md) | Three starts in ten minutes, then `hub unhealthy` |
| [req-003-job-lock.md](requirements/req-003-job-lock.md) | The lifecycle lock and the open-job skip |
| [req-004-launch-agent.md](requirements/req-004-launch-agent.md) | The launch agent install and remove |

## Non-Functional Requirements

| ID | Category | Requirement | Target | Measurement |
|----|----------|------------|--------|-------------|
| NFR-001 | Quality | Statement coverage of the module | 80% or more | `go tool cover -func` total in CI |
| NFR-002 | Supply chain | Third-party Go modules | 0 | `go.mod` holds no `require` line |
| NFR-003 | Safety | The hub allowlist stays exact | 0 changes | `TestReq001AllowlistExact` still passes |
| NFR-004 | Privacy | Mode of `hub-health.json` and the plist | `0600` | A test reads the file mode |

## API Summary

The commands are not HTTP endpoints. The component has no OpenAPI spec.

| Command | Description | Requirement |
|---------|-------------|-------------|
| `ccl hub ensure [--json]` | Check the hub and reopen it when gone | REQ-001, REQ-002, REQ-003 |
| `ccl hub agent install [--json]` | Write and load the launch agent | REQ-004 |
| `ccl hub agent remove [--json]` | Unload and delete the launch agent | REQ-004 |

## Data Model Summary

`hub` owns `hub-health.json` and the plist. The schema is in `src/hub/docs/data-contract.md`. `lifecycle` keeps `job.json` and `job.lock` and adds no field.

| Entity | Owner Component | Key Fields | Relationships |
|--------|----------------|------------|--------------|
| Health file | hub | `state`, `detail`, `updatedAt`, `starts` | none |
| Launch agent plist | hub | `Label`, `ProgramArguments`, `RunAtLoad`, `StartInterval` | none |
| Job lock and job file | lifecycle | `pid`, `startedAt`, `phase` | `hub` reads through `TakeLock` and `JobOpen` |

## Component Interactions

```mermaid
flowchart LR
    C[cli: src/cli/hub.go] -->|Ensure| S[hub Supervisor]
    C -->|Install, Remove| A[hub Agent]
    S -->|TakeLock, JobOpen| L[lifecycle]
    S -->|Running, Start| H[hub Starter]
    H -->|Open, Close| T[terminal]
    H -->|List, Add, Update| G[registry]
    S -->|reads and writes| F[hub-health.json]
    A -->|bootstrap, bootout| D[launchctl]
```

## Test impact

| Cause | Test | Unit |
|-------|------|------|
| Backlog entry id 0000023 | none found. The pack tests that name `0000023` refer to a pack feature, not this entry. | U1 |
| New test file | none found. The repo's own tests live beside the Go code. | U1 |
| Skill count, skill-text budget, size cap | none found. The run edits no skill. | none |
| Workflow job or step edit | none found. The run edits no workflow. | none |
| Reference file edit | none found. | none |
| Existing `hub` usage line | `src/cli/hub_test.go` reads `hubUsage`. Update it with the new line. | U4 |

## Branch-point reads

Read from the local initiative branch at commit `75ed553`. `origin` has no `initiative/` ref.

| File | Commit read | Unit |
|------|-------------|------|
| `src/lifecycle/lock.go` | 77aa2c7 local | U1 |
| `src/lifecycle/state.go` | 75ed553 local | U1 |
| `src/hub/start.go` | 7505873 local | U2 |
| `src/hub/start_test.go` | 7505873 local | U2 |
| `src/hub/supervisor.go`, `src/hub/health.go`, `src/hub/agent.go` and their tests | new | U2, U3 |
| `src/cli/hub.go` and `src/cli/hub_test.go` | 7505873 local | U4 |
| `src/hub/component.yml` | 7505873 local | U5 |
| `src/lifecycle/component.yml` | 75ed553 local | U5 |
| `src/cli/component.yml` | 75ed553 local | U5 |
| `product.yml` | 75ed553 local | U5 |
| `docs/component-registry.md`, `docs/dependency-graph.md`, `docs/architecture-overview.md`, `docs/decisions-index.md` | 75ed553 local | U6 |

## Concurrency plan

U1 exports the lock calls. U2 writes the supervisor and the health file. U3 writes the agent. U4 writes the commands. U5 writes the component docs. U6 writes the living docs.

| Unit | Depends on | Writes | Batch | Sequential reason | Shared resources |
|------|-----------|--------|-------|-------------------|------------------|
| U1 | none | `src/lifecycle/lock.go`, `src/lifecycle/lock_test.go` | 1 | The supervisor calls these exports. | none |
| U2 | U1 | `src/hub/start.go`, `src/hub/supervisor.go`, `src/hub/health.go` and their tests | 2 | `Ensure` calls `TakeLock` from U1. | none |
| U3 | U1 | `src/hub/agent.go`, `src/hub/agent_test.go` | 2 | none | none |
| U4 | U2, U3 | `src/cli/hub.go`, `src/cli/hub_test.go` | 3 | The commands call U2 and U3. | none |
| U5 | U4 | `src/hub/component.yml`, `src/hub/docs/*`, `src/lifecycle/component.yml`, `src/lifecycle/docs/*`, `src/cli/component.yml`, `src/cli/docs/*` | 4 | The docs describe the finished code. | none |
| U6 | U5 | `docs/*`, `product.yml` | 5 | The docs describe the finished code. | none |

## Assumptions

| ID | Assumption | Impact if Wrong |
|----|-----------|----------------|
| A-001 | A launchd user agent can open a Terminal window. | Each start fails, and the backoff writes `hub unhealthy`. |
| A-002 | `StartInterval` of 60 runs the job each minute in a login session. | The hub stays down until the next login. |
| A-003 | The `ccl` binary stays at the path the plist names. | The agent fails each run. |

## Open Questions

None.
