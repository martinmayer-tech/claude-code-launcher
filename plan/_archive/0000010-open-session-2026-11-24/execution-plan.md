# Execution Plan - Open a session with Remote Control

> Every requirement traces to a user story or acceptance criterion.

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000010-open-session
**Version:** 0.6.0
**Status:** active

## Active Skills

| Skill | Scope | Purpose |
|-------|-------|---------|
| none | plan | No capability skill applies. |

## Functional Requirements Directory

Functional requirements live in `plan/current/requirements/`.

| File | Requirement |
|------|------------|
| [req-001-open-session.md](requirements/req-001-open-session.md) | Open a session with `ccl open` |
| [req-002-session-names.md](requirements/req-002-session-names.md) | Default name, suffix, and name rule |
| [req-003-registry-record.md](requirements/req-003-registry-record.md) | Record a running entry |

## Non-Functional Requirements

| ID | Category | Requirement | Target | Measurement |
|----|----------|------------|--------|-------------|
| NFR-001 | Quality | Statement coverage of the module | 80% or more | `go tool cover -func` total in CI |
| NFR-002 | Supply chain | Third-party Go modules | 0 | `go.mod` holds no `require` line |
| NFR-003 | Safety | A folder with no `.git` opens a window | Never | Test `TestReq001NoGitFolder` fails if it does |

## API Summary

`ccl open` is a command, not an HTTP endpoint. The component has no OpenAPI spec.

| Command | Description | Requirement |
|---------|-------------|-------------|
| `ccl open [--json] {repo} [--name {n}]` | Open a session | REQ-001, REQ-002, REQ-003 |

## Data Model Summary

`sessions` owns no data. It writes registry entries through `registry.Registry.Add`. The schema is in `src/registry/docs/data-contract.md`.

| Entity | Owner Component | Key Fields | Relationships |
|--------|----------------|------------|--------------|
| Session entry | registry | `name`, `repoPath`, `sessionId`, `windowId`, `tty`, `status` | none |

## Component Interactions

```mermaid
flowchart LR
    C[cli: src/cli/open.go] -->|List, Resolve| R[repos]
    C -->|Open| S[sessions]
    S -->|Open, Close| T[terminal]
    S -->|List, Add| G[registry]
```

## Test impact

| Cause | Test | Unit |
|-------|------|------|
| Backlog entry id 0000011 | none found. | U4 |
| New test file | none found. The repo's own tests live beside the Go code. | U1 |
| Skill count, skill-text budget, size cap | none found. The run edits no skill. | none |
| Workflow job or step edit | none found. The run edits no workflow. | none |
| Reference file edit | none found. | none |

## Branch-point reads

Read from `origin/initiative/0000001-initial-build` at commit `39f3479`.

| File | Commit read | Unit |
|------|-------------|------|
| `src/sessions/*.go` | new | U1 |
| `src/cli/open.go` | new | U2 |
| `src/sessions/component.yml` and `src/sessions/docs/*` | new | U3 |
| `src/cli/component.yml` | 39f3479 | U4 |
| `src/cli/docs/*` | 39f3479 | U4 |
| `product.yml` | 39f3479 | U4 |
| `docs/component-registry.md` | 39f3479 | U4 |
| `docs/dependency-graph.md` | 39f3479 | U4 |
| `docs/architecture-overview.md` | 39f3479 | U4 |
| `docs/decisions-index.md` | 39f3479 | U4 |

## Concurrency plan

U1 writes the opener. U2 writes the `ccl open` command. U3 writes the component docs. U4 writes the living docs.

| Unit | Depends on | Writes | Batch | Sequential reason | Shared resources |
|------|-----------|--------|-------|-------------------|------------------|
| U1 | none | `src/sessions/*.go`, `src/sessions/*_test.go` | 1 | none | none |
| U3 | none | `src/sessions/docs/*` | 1 | none | none |
| U2 | U1 | `src/cli/open.go`, `src/cli/open_test.go` | 2 | The command calls the opener from U1. | none |
| U4 | U2, U3 | `docs/*`, `src/cli/component.yml`, `src/cli/docs/*`, `product.yml` | 3 | The docs describe the finished code. | none |

## Assumptions

| ID | Assumption | Impact if Wrong |
|----|-----------|----------------|
| A-001 | Claude Code accepts `--session-id`, `--name`, and `--remote-control` together. | The window shows a claude error. |
| A-002 | A git repo holds `.git` as a folder or a file. | `ccl open` refuses a valid repo. |

## Open Questions

None.
