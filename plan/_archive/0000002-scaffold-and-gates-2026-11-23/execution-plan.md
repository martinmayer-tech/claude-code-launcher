# Execution Plan - Scaffold and quality gates

> Every requirement traces to a user story and acceptance criteria.

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000002-scaffold-and-gates
**Version:** 0.1.0
**Status:** active

## Active Skills

| Skill | Scope | Purpose |
|-------|-------|---------|
| none | plan | No capability skill applies. |

## Functional Requirements Directory

Functional requirements live in `plan/current/requirements/`, one user story per file.

| File | Requirement |
|------|------------|
| [req-001-version-output.md](requirements/req-001-version-output.md) | Print the version as text or JSON |
| [req-002-command-registry.md](requirements/req-002-command-registry.md) | Register commands from their own files |
| [req-003-doctor-skeleton.md](requirements/req-003-doctor-skeleton.md) | Run registered doctor checks |
| [req-004-quality-gates.md](requirements/req-004-quality-gates.md) | Run every gate in one macOS CI job |

## Non-Functional Requirements

| ID | Category | Requirement | Target | Measurement |
|----|----------|------------|--------|-------------|
| NFR-001 | Quality | Statement coverage | 80% or more | `go tool cover -func` total in CI |
| NFR-002 | Security | Third-party Go modules | 0 | `go.mod` holds no `require` line |

## API Summary

The scaffold builds no network API. The command-line surface is in the requirements.

| Method | Path | Description | Feature |
|--------|------|-------------|---------|
| none | none | none | none |

## Data Model Summary

The `cli` component owns no data.

| Entity | Owner Component | Key Fields | Relationships |
|--------|----------------|------------|--------------|
| none | cli | none | none |

## Component Interactions

```mermaid
flowchart LR
    M[main] -->|Run| R[registry]
    R -->|dispatch| C[command files]
    C -->|RegisterCheck| D[doctor checks]
```

## Test impact

| Cause | Test | Unit |
|-------|------|------|
| Workflow job or step edit | none found. The step adds `go.yml` and leaves `ravintio.yml` alone. | U2 |
| Pinned actions | `ravintio-zero/tests/test-0000394-req-002-pinned-actions.sh` reads every workflow file, so U2 pins each action by SHA. | U2 |
| Backlog entry id | none found. The pull-in deleted entry 0000003 and rebuilt the index. | none |
| New test file | repo-wide style tests only. The Go tests live in `src/cli/`. | U1 |

## Branch-point reads

| File | Commit read | Unit |
|------|-------------|------|
| `go.mod` | new | U1 |
| `.golangci.yml` | new | U1 |
| `src/cli/` | new | U1 |
| `scripts/coverage-gate.sh` | new | U2 |
| `scripts/file-gates.sh` | new | U2 |
| `.github/workflows/go.yml` | new | U2 |
| `ravintio-overrides/library-standards/go/prefer-avoid.md` | new | U4 |
| `product.yml` | new | U3 |
| `docs/about.md` | new | U3 |
| `src/cli/component.yml` | new | U3 |

## Concurrency plan

| Unit | Depends on | Writes | Batch | Sequential reason | Shared resources |
|------|-----------|--------|-------|-------------------|------------------|
| U1 | none | src/cli/, go.mod, .golangci.yml | 1 | none | none |
| U2 | none | scripts/, .github/workflows/go.yml | 1 | none | none |
| U4 | none | ravintio-overrides/library-standards/go/prefer-avoid.md | 1 | none | none |
| U3 | U1 | docs/, product.yml, src/cli/component.yml, src/cli/docs/ | 2 | The manifest and docs describe the finished code. | none |

## Assumptions

| ID | Assumption | Impact if Wrong |
|----|-----------|----------------|
| A-001 | The `macos-latest` runner has `plutil` and `osacompile`. | The CI job fails and the step adds an install line. |
| A-002 | `setup-go` can install the Go version in `go.mod`. | CI fails at setup and the step lowers the version. |

## Open Questions

| ID | Question | Blocking |
|----|----------|----------|
| none | none | none |
