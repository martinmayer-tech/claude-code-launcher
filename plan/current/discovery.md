---
title: "Discovery - 0000002-scaffold-and-gates"
summary: "Raw discovery-pass findings: what the orchestrator knew before coaching began."
---
# Discovery - 0000002-scaffold-and-gates

> Raw findings only. Decisions belong in `design.md`.

## Header (all modes)

| Field | Value |
|-------|-------|
| Adoption mode detected | `greenfield` |
| Detection signal | The repo holds no `product.yml`, no `docs/about.md`, no Go module, and no archive. Only the pack and the initiative exist. |
| Git pre-flight | Branch `feat/0000002-scaffold-and-gates`, cut by the driver from `initiative/0000001-initial-build`. An initiative step skips the main sync question. |
| Skills inbox | empty |
| Track | full |

## Mode Findings

### Greenfield

- Repo instructions (`ravintio-overrides/instructions/`): standing agent permissions, and a rule to grep the tests before a file move.
- Version baseline: `0.0.0`. The step's minor bump releases `0.1.0` at merge.
- Toolchain: Go, `golangci-lint`, and `gofumpt` came from Homebrew in this session. `govulncheck` came from `go install`.
- CI today: `.github/workflows/ravintio.yml` runs pack checks on `ubuntu-latest`. It has no Go job.
- Backlog entry 0000003 gives the scope, and the chart gives the decisions, dependencies, and criteria.
