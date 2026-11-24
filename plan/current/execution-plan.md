# Execution Plan - Hub session

> Every requirement traces to a user story or acceptance criterion.

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000020-hub-session
**Version:** 0.7.0
**Status:** active

## Active Skills

| Skill | Scope | Purpose |
|-------|-------|---------|
| none | plan | No capability skill applies. |

## Functional Requirements Directory

Functional requirements live in `plan/current/requirements/`.

| File | Requirement |
|------|------------|
| [req-001-hub-folder.md](requirements/req-001-hub-folder.md) | Hub folder and allowlist |
| [req-002-hub-start.md](requirements/req-002-hub-start.md) | `ccl hub start` and the registry entry |
| [req-003-one-hub.md](requirements/req-003-one-hub.md) | No second hub |
| [req-004-hub-resume.md](requirements/req-004-hub-resume.md) | Resume and update status |

## Non-Functional Requirements

| ID | Category | Requirement | Target | Measurement |
|----|----------|------------|--------|-------------|
| NFR-001 | Quality | Statement coverage of the module | 80% or more | `go tool cover -func` total in CI |
| NFR-002 | Supply chain | Third-party Go modules | 0 | `go.mod` holds no `require` line |
| NFR-003 | Safety | Allowed subcommands beyond the five named | 0 | Test `TestReq001AllowlistExact` fails if one appears |

## API Summary

`ccl hub start` is a command, not an HTTP endpoint. The component has no OpenAPI spec.

| Command | Description | Requirement |
|---------|-------------|-------------|
| `ccl hub start [--json]` | Open or resume the hub | REQ-001, REQ-002, REQ-003, REQ-004 |

## Data Model Summary

`hub` owns the hub folder files and no table. It writes one registry entry through `registry.Registry`. The schema stays at version 1, because `Entry` already holds `hub`. The schema is in `src/registry/docs/data-contract.md`.

| Entity | Owner Component | Key Fields | Relationships |
|--------|----------------|------------|--------------|
| Session entry | registry | `name`, `repoPath`, `sessionId`, `windowId`, `tty`, `status`, `hub` | none |
| Hub folder files | hub | `CLAUDE.md`, the `ccl` skill, `settings.json` | none |

## Component Interactions

```mermaid
flowchart LR
    C[cli: src/cli/hub.go] -->|Start| H[hub]
    H -->|Open, Close| T[terminal]
    H -->|List, Add, Update| G[registry]
    H -->|OnTTY| P[process table]
    H -->|reads| U[update-status.json]
```

## Test impact

| Cause | Test | Unit |
|-------|------|------|
| Backlog entry id 0000021 | none found. | U1 |
| New test file | none found. The repo's own tests live beside the Go code. | U1 |
| Skill count, skill-text budget, size cap | none found. The run edits no skill. | none |
| Workflow job or step edit | none found. The run edits no workflow. | none |
| Reference file edit | none found. | none |

## Branch-point reads

Read from `origin/initiative/0000001-initial-build` at commit `08d8a99`.

| File | Commit read | Unit |
|------|-------------|------|
| `src/hub/*.go` | new | U1, U2 |
| `src/cli/hub.go` | new | U3 |
| `src/hub/component.yml` and `src/hub/docs/*` | new | U4 |
| `src/cli/component.yml` | 08d8a99 | U5 |
| `src/cli/docs/*` | 08d8a99 | U5 |
| `product.yml` | 08d8a99 | U5 |
| `docs/component-registry.md` | 08d8a99 | U5 |
| `docs/dependency-graph.md` | 08d8a99 | U5 |
| `docs/architecture-overview.md` | 08d8a99 | U5 |
| `docs/decisions-index.md` | 08d8a99 | U5 |

## Concurrency plan

U1 writes the hub folder files. U2 writes the start logic. U3 writes the command. U4 writes the component docs. U5 writes the living docs.

| Unit | Depends on | Writes | Batch | Sequential reason | Shared resources |
|------|-----------|--------|-------|-------------------|------------------|
| U1 | none | `src/hub/files.go`, `src/hub/files_test.go` | 1 | Every later unit builds on the folder files. | none |
| U2 | U1 | `src/hub/start.go`, `src/hub/start_test.go` | 2 | `Start` calls `Install` from U1. | none |
| U3 | U2 | `src/cli/hub.go`, `src/cli/hub_test.go` | 3 | The command calls `Start` from U2. | none |
| U4 | U3 | `src/hub/docs/*` | 4 | The docs describe the finished code. | none |
| U5 | U4 | `docs/*`, `src/cli/component.yml`, `src/cli/docs/*`, `product.yml` | 5 | The docs describe the finished code. | none |

## Assumptions

| ID | Assumption | Impact if Wrong |
|----|-----------|----------------|
| A-001 | Claude Code accepts `--remote-control Launcher` with `--name hub`. | The window shows a claude error. |
| A-002 | Claude Code applies deny, then ask, then allow. | `close --all` runs without a prompt. |
| A-003 | Claude Code reads `.claude/settings.json` and the skill from its working folder. | The hub asks for each command. |

## Open Questions

None.
