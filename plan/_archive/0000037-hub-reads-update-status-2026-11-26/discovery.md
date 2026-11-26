---
title: "Discovery - 0000037-hub-reads-update-status"
summary: "Raw discovery-pass findings: what the orchestrator knew before coaching began."
---
# Discovery - 0000037-hub-reads-update-status

## Header (all modes)

| Field | Value |
|-------|-------|
| Adoption mode detected | `standard-iterative` |
| Detection signal | Source in `src/` beside `plan/_archive/` |
| Git pre-flight | Branch `feat/0000037-hub-reads-update-status`, cut by the driver from the initiative branch |
| Skills inbox | empty |
| Track | full |

## Mode Findings

### Standard Iterative

- Current version (`docs/about.md`): `0.12.1`
- Prior features (`plan/_archive/`): 0000001 initial build initiative and its steps, including 0000022-hub-supervisor and 0000032-terminal-adapter-real-terminal.
- Component map: `hub` reads the update status file. `lifecycle` owns and writes it. `cli` wires the two.
- Fault source: `src/cli/hub.go` line 45 passes `update-status.json`. `src/lifecycle/status.go` line 14 writes `update.json`. The tests in `src/cli/hub_test.go` and `src/hub/start_test.go` also use the wrong name.
- Docs that name the wrong file: `src/hub/docs/dependencies.md`, `src/hub/docs/quirks.md`, `src/hub/component.yml`.
- Queue: no items name step 3.
