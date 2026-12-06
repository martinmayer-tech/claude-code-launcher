---
title: "Discovery - 0000091-install-stamps-the-version"
summary: "Raw discovery-pass findings: what the orchestrator knew before coaching began."
---
# Discovery - 0000091-install-stamps-the-version

## Header (all modes)

| Field | Value |
|-------|-------|
| Adoption mode detected | `standard-iterative` |
| Detection signal | source in `src/` beside an archive in `plan/_archive/` |
| Git pre-flight | `feat/0000091-install-stamps-the-version`, cut by the driver from the initiative branch at 7312857 |
| Skills inbox | empty |
| Track | light |

## Mode Findings

### Standard Iterative

- Current version (`docs/about.md`): `0.25.0`
- Prior features (`plan/_archive/`): the latest is 0000076, TUI projects and colour (2026-11-30), steps 0000077 to 0000080.
- Constraining ADRs: ADR-0000016 (fixed install path and ad hoc signing), ADR-0000031 (legacy hub cleanup on install).
- Component map: `cli` owns `ccl install` and `Version`. `install` copies and signs the binary.
- Version source: `src/cli/cli.go` sets `Version = "dev"`. Only `-ldflags` changes it.
- Repo instructions: `agent-permissions.md`, `grep-tests-before-moving-files.md`.
