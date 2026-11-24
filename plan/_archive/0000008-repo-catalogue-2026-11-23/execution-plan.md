# Execution Plan - Repo catalogue

> Every requirement traces to a user story or acceptance criterion.

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000008-repo-catalogue
**Version:** 0.2.0
**Status:** active

## Active Skills

| Skill | Scope | Purpose |
|-------|-------|---------|
| none | plan | No capability skill applies. |

## Functional Requirements Directory

Functional requirements live in `plan/current/requirements/`.

| File | Requirement |
|------|------------|
| [req-001-repo-roots.md](requirements/req-001-repo-roots.md) | Roots from `CCL_ROOTS`, the config file, or `~/d` |
| [req-002-repo-scan.md](requirements/req-002-repo-scan.md) | Scan the roots and list repos with `ccl repos` |
| [req-003-name-resolution.md](requirements/req-003-name-resolution.md) | Resolve a name by exact match, then unique prefix |

## Non-Functional Requirements

| ID | Category | Requirement | Target | Measurement |
|----|----------|------------|--------|-------------|
| NFR-001 | Quality | Statement coverage of the module | 80% or more | `go tool cover -func` total in CI |
| NFR-002 | Supply chain | Third-party Go modules | 0 | `go.mod` holds no `require` line |
| NFR-003 | Safety | Ambiguous prefix resolves to a repo | Never | Test `TestReq003AmbiguousPrefix` fails if it does |

## API Summary

`ccl repos` is a command, not an HTTP endpoint. The component has no OpenAPI spec.

| Command | Description | Requirement |
|---------|-------------|-------------|
| `ccl repos [--json]` | List the repos under the roots | REQ-002 |
| `ccl repos [--json] {name}` | Resolve one name | REQ-003 |

## Data Model Summary

The full schema is in `src/repos/docs/data-contract.md`.

| Entity | Owner Component | Key Fields | Relationships |
|--------|----------------|------------|--------------|
| Repo config file | repos | `schemaVersion`, `roots`, `aliases` | none |

## Component Interactions

```mermaid
flowchart LR
    C[cli: src/cli/repos.go] -->|Load, Roots, Scan, Resolve| R[repos]
    R -->|read| F[~/.ccl/repos.json]
    R -->|read dir| T[root folders]
```

## Test impact

| Cause | Test | Unit |
|-------|------|------|
| Backlog entry id 0000009 | `ravintio-zero/tests/test-0000009-rail-tightening.sh` names an unrelated pack id. none found for this entry. | U4 |
| New test file | none found. The repo's own tests live beside the Go code. | U1 |
| Skill count, skill-text budget, size cap | none found. The run edits no skill. | none |
| Workflow job or step edit | none found. The run edits no workflow. | none |
| Reference file edit | none found. | none |

## Branch-point reads

Read from `origin/initiative/0000001-initial-build` at commit `37cb524`.

| File | Commit read | Unit |
|------|-------------|------|
| `src/repos/*.go` | new | U1, U2, U3 |
| `src/cli/repos.go` | new | U4 |
| `src/cli/component.yml` | 37cb524 | U6 |
| `src/cli/docs/dependencies.md` | 37cb524 | U6 |
| `src/cli/docs/purpose.md` | 37cb524 | U6 |
| `src/repos/component.yml` and `src/repos/docs/*` | new | U5 |
| `product.yml` | 37cb524 | U6 |
| `docs/component-registry.md` | 37cb524 | U6 |
| `docs/dependency-graph.md` | 37cb524 | U6 |
| `docs/architecture-overview.md` | 37cb524 | U6 |
| `docs/decisions-index.md` | 37cb524 | U6 |

## Concurrency plan

U1 writes the name rule and the config. U2 writes the scan. U3 writes resolution. U4 writes the `ccl repos` command. U5 writes the component docs. U6 writes the living docs.

| Unit | Depends on | Writes | Batch | Sequential reason | Shared resources |
|------|-----------|--------|-------|-------------------|------------------|
| U1 | none | `src/repos/names.go`, `src/repos/config.go`, `src/repos/config_test.go` | 1 | none | none |
| U5 | none | `src/repos/component.yml`, `src/repos/docs/*` | 1 | none | none |
| U2 | U1 | `src/repos/scan.go`, `src/repos/scan_test.go` | 2 | The scan uses the name rule from U1. | none |
| U3 | U2 | `src/repos/resolve.go`, `src/repos/resolve_test.go` | 3 | Resolution reads the `Repo` type from U2. | none |
| U4 | U3 | `src/cli/repos.go`, `src/cli/repos_test.go` | 4 | The command calls every function of `repos`. | none |
| U6 | U4, U5 | `docs/*`, `src/cli/component.yml`, `src/cli/docs/*`, `product.yml` | 5 | The docs describe the finished code. | none |

## Assumptions

| ID | Assumption | Impact if Wrong |
|----|-----------|----------------|
| A-001 | A git repo holds `.git` as a folder or a file. | The scan misses a repo. |
| A-002 | Repos sit one level below a root. | A nested repo has no name. |

## Open Questions

None.
