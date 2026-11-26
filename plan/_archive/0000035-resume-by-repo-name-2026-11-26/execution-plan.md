# Execution Plan - Resume by short repo name

> Every requirement must be traceable to a user story or acceptance criterion.

**Skill:** [plan](../skills/ravintio-plan/SKILL.md)
**Feature:** 0000035-resume-by-repo-name
**Version:** 0.12.2
**Status:** active

## Active Skills

| Skill | Scope | Purpose |
|-------|-------|---------|
| None | plan | No capability skill applies. |

## Functional Requirements Directory

Functional requirements are split into individual files, one user story per file, at `plan/current/requirements/`.

| File | Requirement |
|------|------------|
| [req-001-resume-by-repo-name.md](requirements/req-001-resume-by-repo-name.md) | `ccl resume` resolves a short repo name and keeps the path form |

## Non-Functional Requirements

| ID | Category | Requirement | Target | Measurement |
|----|----------|------------|--------|-------------|
| NFR-001 | Reliability | The tests use fakes and run with no network | 0 network calls | `go test ./src/cli/...` |

## API Summary

None. The step adds no endpoint.

## Data Model Summary

None. The step owns and writes no data.

## Component Interactions

```mermaid
flowchart LR
    A[cli resume] -->|Go call| B[cli openRepoFolder]
    B -->|Go call| C[repos Resolve]
```

## Test impact

| Cause | Test | Unit |
|-------|------|------|
| Backlog entry id 0000027 | none found | U1 |
| Reference or skill edit | none found | U1 |
| Moved file | none found, the step moves no file | U1 |

## Branch-point reads

| File | Commit read | Unit |
|------|-------------|------|
| `src/cli/resume.go` | 6d42d35 | U1 |
| `src/cli/resume_test.go` | 6d42d35 | U1 |
| `src/resume/docs/scope.md` | 6d42d35 | U2 |
| `src/resume/docs/interface-contract.md` | 6d42d35 | U2 |
| `src/cli/docs/test-coverage.md` | 6d42d35 | U2 |
| `docs/architecture-overview.md` | 6d42d35 | U3 |

## Concurrency plan

| Unit | Depends on | Writes | Batch | Sequential reason | Shared resources |
|------|-----------|--------|-------|-------------------|------------------|
| U1 | none | `src/cli/resume.go`, `src/cli/resume_test.go` | 1 | The code and tests come first. The docs describe them. | none |
| U2 | U1 | `src/resume/docs/scope.md`, `src/resume/docs/interface-contract.md`, `src/resume/docs/purpose.md`, `src/cli/docs/test-coverage.md`, `src/cli/docs/interface-contract.md`, `src/cli/component.yml` | 2 | none | none |
| U3 | U1 | `docs/architecture-overview.md` | 2 | none | none |

## Assumptions

| ID | Assumption | Impact if Wrong |
|----|-----------|----------------|
| A-001 | `openRepoFolder` holds the wanted rule | The step adds a second copy of the rule |

## Open Questions

None.
