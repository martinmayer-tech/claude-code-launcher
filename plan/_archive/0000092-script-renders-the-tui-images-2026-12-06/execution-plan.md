# Execution Plan - A script renders the TUI images

**Feature:** 0000092-script-renders-the-tui-images
**Version:** 0.26.1
**Status:** active

## Active Skills

None.

## Functional Requirements Directory

| File | Requirement |
|------|------------|
| [req-001-render-script.md](requirements/req-001-render-script.md) | One script renders every capture |

## Non-Functional Requirements

| ID | Category | Requirement | Target | Measurement |
|----|----------|------------|--------|-------------|
| NFR-001 | Performance | The script renders the full capture set | Under 30 seconds | A timed local test |

## Component Interactions

```mermaid
flowchart LR
    T[TestCaptureFrames] -->|.ansi files| S[render-tui-images.sh]
    S -->|freeze| P[PNG files]
```

## Test impact

| Cause | Test | Unit |
|-------|------|------|
| Backlog entry id 0000085 | none found | u1 |
| New test file | none found | u1 |

## Branch-point reads

| File | Commit read | Unit |
|------|-------------|------|
| `scripts/render-tui-images.sh` | new | u1 |
| `src/tui/render_script_test.go` | new | u1 |
| `src/tui/component.yml` | f3aed55 | u2 |
| `src/tui/docs/interface-contract.md` | f3aed55 | u2 |
| `src/tui/docs/test-coverage.md` | f3aed55 | u2 |
| `src/tui/docs/quirks.md` | f3aed55 | u2 |
| `src/tui/docs/dependencies.md` | 1aa1ca5 | u2 |
| `docs/component-registry.md` | 5e516e6 | u2 |
| `docs/dependency-graph.md` | 5e516e6 | u2 |
| `docs/architecture-overview.md` | 5e516e6 | u2 |

## Concurrency plan

| Unit | Depends on | Writes | Batch | Sequential reason | Shared resources |
|------|-----------|--------|-------|-------------------|------------------|
| u1 | none | `scripts/render-tui-images.sh`, `src/tui/render_script_test.go` | 1 | the docs describe its behaviour | none |
| u2 | u1 | `src/tui/component.yml`, `src/tui/docs/interface-contract.md`, `src/tui/docs/test-coverage.md`, `src/tui/docs/quirks.md`, `src/tui/docs/dependencies.md`, `docs/component-registry.md`, `docs/dependency-graph.md`, `docs/architecture-overview.md`, `plan/changelog/` | 2 | it describes the finished script | none |

## Assumptions

| ID | Assumption | Impact if Wrong |
|----|-----------|----------------|
| A-001 | A window of 900 by 560 pixels holds 100 by 30 cells | An image cuts off a frame |
| A-002 | The chart's `light-*` row covers a light capture with a prefix | A prefixed light capture gets a white background that the chart did not ask for |

## Open Questions

None.
