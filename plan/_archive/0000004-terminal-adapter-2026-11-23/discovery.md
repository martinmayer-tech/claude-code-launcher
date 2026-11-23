---
title: "Discovery - 0000004-terminal-adapter"
summary: "Raw discovery-pass findings: what the orchestrator knew before coaching began."
---
# Discovery - 0000004-terminal-adapter

> Raw findings only. Decisions belong in `design.md`.

## Header (all modes)

| Field | Value |
|-------|-------|
| Adoption mode detected | `standard-iterative` |
| Detection signal | The repo holds source under `src/cli/` and one archived run in `plan/_archive/`. |
| Git pre-flight | Branch `feat/0000004-terminal-adapter`, cut by the driver from `initiative/0000001-initial-build`. An initiative step skips the main sync question. |
| Skills inbox | empty |
| Track | full |

## Mode Findings

### Standard Iterative

- Current version (`docs/about.md`): `0.1.0`. The charted minor bump releases `0.2.0` at merge.
- Prior features (`plan/_archive/`): 0000002-scaffold-and-gates, 2026-11-23. It added the `cli` component, the command registry, and the CI gates.
- Constraining ADRs: 0000001 allows the Go standard library only. 0000002 makes commands register themselves from `init`.
- Component map (`docs/`): one component, `cli`, which owns no data.
- Repo instructions (`ravintio-overrides/instructions/`): standing agent permissions, and a rule to grep the tests before a file move.
- Toolchain: Go 1.27.4, `golangci-lint`, `gofumpt`, `osacompile`, and `plutil` are present. `govulncheck` came from `go install` in this session.
- CI today: `.github/workflows/go.yml` runs the Go gates on `macos-latest`. The `osacompile` gate finds no `.applescript` file until this step adds two.
- Backlog entry 0000005 gives the scope. The chart gives two decisions for this step and one criterion that only the human can check locally.
- Retrospective of step 1: its open change concerns the pack suite time budget. It does not affect this step.
