---
title: "Discovery - 0000039-hub-supervisor-stops"
summary: "Raw discovery-pass findings: what the orchestrator knew before coaching began."
---
# Discovery - 0000039-hub-supervisor-stops

## Header (all modes)

| Field | Value |
|-------|-------|
| Adoption mode detected | `standard-iterative` |
| Detection signal | Source in `src/` beside `plan/_archive/` |
| Git pre-flight | Branch `feat/0000039-hub-supervisor-stops`, cut by the driver from the initiative branch |
| Skills inbox | empty |
| Track | full |

## Mode Findings

### Standard Iterative

- Current version (`docs/about.md`): `0.12.2`
- Prior features (`plan/_archive/`): 0000022-hub-supervisor, 0000032-terminal-adapter-real-terminal, 0000037-hub-reads-update-status.
- Component map: `hub` owns the supervisor and `hub-health.json`. `terminal` closes windows. `cli` wires `ccl hub start` and `ccl hub ensure`.
- Fault source: `src/hub/supervisor.go` allows 3 starts in any 10 minutes, then tries again. `src/hub/start.go` leaves a window open when the registry write fails, and a failed `Terminal.Open` leaves a window the adapter opened.
- Existing state: `hub-health.json` holds `ok` or `unhealthy`. `unhealthy` clears when the backoff window ends.
- Queue: no items name step 4.
