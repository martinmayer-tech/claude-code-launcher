---
title: "Discovery - 0000008-repo-catalogue"
summary: "Raw discovery-pass findings: what the orchestrator knew before coaching began."
---
# Discovery - 0000008-repo-catalogue

> Raw findings only. Decisions belong in `design.md`.

## Header (all modes)

| Field | Value |
|-------|-------|
| Adoption mode detected | `standard-iterative` |
| Detection signal | `plan/_archive/` holds the run of step 1, and `src/cli/` holds its source. |
| Git pre-flight | Branch `feat/0000008-repo-catalogue`, cut by the driver from `initiative/0000001-initial-build`. An initiative step skips the main sync question. |
| Skills inbox | empty |
| Track | full |

## Mode Findings

### Standard Iterative

- Current version (`docs/about.md` and `product.yml`): `0.1.0`. The step's minor bump releases `0.2.0` at merge. The merge queue sets the version.
- Prior features (`plan/_archive/`): `0000002-scaffold-and-gates`, 2026-11-23. It added the `ccl` entry point, the command registry, the doctor skeleton, and the CI gates.
- Constraining ADRs:
  - ADR-0000001: Go with the standard library only. `go.mod` holds no `require` line.
  - ADR-0000002: Each command registers from its own `init` function, in package `cli`.
- Component and data-ownership map: one component, `cli`, which owns no data. This step adds `repos`, which owns the repo config.
- Repo instructions (`ravintio-overrides/instructions/`): standing agent permissions, and a rule to grep the tests before a file move.
- Go library standards (`ravintio-overrides/library-standards/go/`): one command file per command in `src/cli/`, results through `Context.Print`, and 80% statement coverage.
- Gates today: `gofumpt`, `golangci-lint`, `govulncheck`, `go test -race`, a coverage gate, and `scripts/file-gates.sh`. The machine has `go`, `gofumpt`, and `golangci-lint` installed.
- Backlog entry 0000009 gives the scope. The chart gives one decision row for this step: "Two steps conflict on the same file". It also gives one schema row, an additive repo config file.
- The initiative queue holds no item for step 4. No migration is pending.
