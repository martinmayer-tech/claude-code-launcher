---
title: "Discovery - 0000090-project-names-from-path"
summary: "Raw discovery-pass findings: what the orchestrator knew before coaching began."
---
# Discovery - 0000090-project-names-from-path

## Header (all modes)

| Field | Value |
|-------|-------|
| Adoption mode detected | `standard-iterative` |
| Detection signal | source in `src/` beside an archive in `plan/_archive/` |
| Git pre-flight | `feat/0000090-project-names-from-path`, cut by the driver from the initiative branch at 5e516e6 |
| Skills inbox | empty |
| Track | `full` |

## Mode Findings

### Standard Iterative

- Current version (`product.yml`): `0.26.0`
- Prior features (`plan/_archive/`): 0000091, install stamps the release version (2026-12-05). 0000076, TUI projects and colour (2026-11-30).
- Constraining ADRs: ADR-0000023 (`projects` owns project config), ADR-0000027 (the TUI talks to a backend interface), ADR-0000030 (`projects` owns the motion setting).
- Component map: `projects` owns the project folders and the `motion` file. `cli` owns `ccl project`. `tui` imports no other package.
- Default name today: `addProject` in `src/cli/project.go` uses `filepath.Base`. `defaultName` in `src/tui/prompt.go` repeats that rule for the TUI prompt.
- Repo instructions: `agent-permissions.md`, `grep-tests-before-moving-files.md`.
