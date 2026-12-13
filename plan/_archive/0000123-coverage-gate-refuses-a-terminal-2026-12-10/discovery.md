---
title: "Discovery - 0000123-coverage-gate-refuses-a-terminal"
summary: "Raw discovery-pass findings for initiative 0000114 step 5."
---
# Discovery - 0000123-coverage-gate-refuses-a-terminal

## Header (all modes)

| Field | Value |
|-------|-------|
| Adoption mode detected | `standard-iterative` |
| Detection signal | source in `src/` beside `plan/_archive/` |
| Git pre-flight | `feat/0000123-coverage-gate-refuses-a-terminal`, cut by the driver from the initiative branch |
| Skills inbox | `empty` |
| Track | `light` |

## Mode Findings

### Standard Iterative

- Current version (`docs/about.md`, `product.yml`): `0.32.1`
- Prior features (`plan/_archive/`): 0000108 to 0000112 (2026-12-09), TUI session work and the project trust offer
- Constraining ADRs: ADR-0000001, the Go library standards and gates
- Component map: the `cli` component holds the gate script tests in `src/cli/gates_test.go`
- Callers of `scripts/coverage-gate.sh`: `.github/workflows/go.yml` pipes into it, and three tests pass standard input
- CI runs on `macos-latest`
- Queue: no item names step 5
