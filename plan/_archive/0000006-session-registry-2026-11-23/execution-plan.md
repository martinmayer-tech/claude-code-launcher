# Execution Plan - Session registry

> Every requirement traces to a user story and acceptance criteria.

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000006-session-registry
**Version:** 0.2.0
**Status:** active

## Active Skills

| Skill | Scope | Purpose |
|-------|-------|---------|
| none | plan | No capability skill applies. |

## Functional Requirements Directory

Functional requirements live in `plan/current/requirements/`, one user story per file.

| File | Requirement |
|------|------------|
| [req-001-durable-store.md](requirements/req-001-durable-store.md) | Save and load a private, versioned JSON file |
| [req-002-safe-writes.md](requirements/req-002-safe-writes.md) | Write through a temp file under a lock |
| [req-003-reconciliation.md](requirements/req-003-reconciliation.md) | Set each status from live windows and processes |
| [req-004-registry-api.md](requirements/req-004-registry-api.md) | Add, update, remove, and list entries |

## Non-Functional Requirements

| ID | Category | Requirement | Target | Measurement |
|----|----------|------------|--------|-------------|
| NFR-001 | Quality | Statement coverage | 80% or more | `go tool cover -func` total in CI |
| NFR-002 | Security | Third-party Go modules | 0 | `go.mod` holds no `require` line |
| NFR-003 | Security | File modes | Folder `0700`, file `0600` | A test reads the modes with `os.Stat` |

## API Summary

The registry builds no network API. It offers a Go package API.

| Method | Path | Description | Feature |
|--------|------|-------------|---------|
| none | none | none | none |

## Data Model Summary

| Entity | Owner Component | Key Fields | Relationships |
|--------|----------------|------------|--------------|
| Entry in `sessions.json` | registry | name, repoPath, sessionId, windowId, tty, status, hub, createdAt, updatedAt | none |

## Component Interactions

```mermaid
flowchart LR
    C[later commands] -->|API| R[registry]
    R -->|flock and rename| F[sessions.json]
    R -->|WindowLister| W[Terminal adapter]
    R -->|ProcessLister| P[ps -t tty]
```

## Test impact

| Cause | Test | Unit |
|-------|------|------|
| Backlog entry id | none found. The pull-in deleted entry 0000007 and rebuilt the index. | none |
| New test file | repo-wide style tests only. The Go tests live in `src/registry/`. | U1, U2 |
| Workflow job or step edit | none found. The step leaves the workflows alone. | none |

## Branch-point reads

| File | Commit read | Unit |
|------|-------------|------|
| `src/registry/` | new | U1, U2 |
| `src/registry/component.yml` | new | U3 |
| `src/registry/docs/` | new | U3 |
| `docs/component-registry.md` | 37cb524 | U3 |
| `docs/dependency-graph.md` | 37cb524 | U3 |
| `docs/architecture-overview.md` | 37cb524 | U3 |
| `docs/decisions-index.md` | 37cb524 | U3 |
| `go.mod` | 37cb524 | none |

## Concurrency plan

| Unit | Depends on | Writes | Batch | Sequential reason | Shared resources |
|------|-----------|--------|-------|-------------------|------------------|
| U1 | none | src/registry/store.go, src/registry/registry.go, tests | 1 | U2 and U3 build on the entry type and the locked write from U1. | none |
| U2 | U1 | src/registry/reconcile.go, tests | 2 | Reconcile uses the entry type and the locked update from U1. | none |
| U3 | U1, U2 | src/registry/component.yml, src/registry/docs/, docs/ | 3 | The manifest and docs describe the finished code. | none |

## Assumptions

| ID | Assumption | Impact if Wrong |
|----|-----------|----------------|
| A-001 | `syscall.Flock` works on the `macos-latest` runner. | The concurrency test fails and the step swaps the lock call. |
| A-002 | A `tty` value identifies one Terminal tab. | Reconciliation misreads status and a later step adjusts the match. |

## Open Questions

| ID | Question | Blocking |
|----|----------|----------|
| none | none | none |
