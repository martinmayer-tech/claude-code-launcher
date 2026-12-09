# Execution Plan - Project add offers the trust prompt

**Feature:** 0000112-project-add-offers-the-trust-prompt
**Version:** 0.32.0
**Status:** active

## Active Skills

None.

## Functional Requirements Directory

| File | Requirement |
|------|------------|
| [req-001-cli-trust-offer.md](requirements/req-001-cli-trust-offer.md) | The question, the window, and the wait in `ccl project add`, and `Backend.AddProjectAfterTrust` |
| [req-002-tui-trust-offer.md](requirements/req-002-tui-trust-offer.md) | `tui.ErrNotTrusted`, the offer, and the second `enter` |

## Non-Functional Requirements

| ID | Category | Requirement | Target | Measurement |
|----|----------|------------|--------|-------------|
| NFR-001 | Quality | Package coverage stays above the module gate | At least 80% | `scripts/coverage-gate.sh 80` |
| NFR-002 | Performance | The wait polls every 2 seconds and stops after 2 minutes | 2 s and 120 s | A test with a short poll and limit |

## Component Interactions

```mermaid
flowchart LR
    T[tui] -->|AddProject, AddProjectAfterTrust| C[cli]
    C -->|CheckTrusted| P[projects]
    C -->|Open| M[terminal]
```

## Units

| Unit | Work | Requirement |
|------|------|-------------|
| u1-cli-trust-offer | The question, the window, the wait, the backend method, and tests | REQ-001 |
| u2-tui-trust-offer | `ErrNotTrusted`, the interface method, the model state, the fake, and tests | REQ-002 |
| u3-living-docs | Component manifests, component docs, the user guide, and the architecture records | all |

## Test impact

| Cause | Test | Unit |
|-------|------|------|
| Backlog entry id 0000107 | none found | u1 |
| `addProject` split | `src/cli/project_test.go`, `src/cli/project_rename_test.go` | u1 |
| New `Backend` method | `fakeBackend` in `src/tui/model_test.go` | u2 |

## Branch-point reads

| File | Commit read | Unit |
|------|-------------|------|
| `src/cli/project.go` | b791388 | u1 |
| `src/cli/tui_backend.go` | 69745f1 | u1 |
| `src/tui/backend.go` | 69745f1 | u2 |
| `src/tui/model.go` | 69745f1 | u2 |
| `src/tui/prompt.go` | 96bf3b3 | u2 |
| `src/tui/model_test.go` | 69745f1 | u2 |
| `docs/user-guide.md` | 69745f1 | u3 |
| `src/cli/component.yml` | 69745f1 | u3 |
| `src/tui/component.yml` | 69745f1 | u3 |

## Concurrency plan

| Unit | Depends on | Writes | Batch | Sequential reason | Shared resources |
|------|-----------|--------|-------|-------------------|------------------|
| u1 | none | `src/cli/project.go`, `src/cli/project_trust.go`, `src/cli/project_trust_test.go`, `src/cli/tui_backend.go` | 1 | u2 uses the interface method that u1 implements | none |
| u2 | u1 | `src/tui/backend.go`, `src/tui/model.go`, `src/tui/prompt.go`, `src/tui/model_test.go`, `src/tui/trust_test.go` | 2 | it shares the `tui` interface with u1 | none |
| u3 | u1, u2 | `docs/user-guide.md`, the `component.yml` of `cli` and `tui`, and the docs of those components | 3 | it describes the finished behaviour | none |

## Assumptions

| ID | Assumption | Impact if Wrong |
|----|-----------|----------------|
| A-001 | Claude Code writes the trust flag when the human accepts the prompt | The wait times out |
| A-002 | `claude` is on the path of the launcher script | The window shows an error |

## Open Questions

None.
