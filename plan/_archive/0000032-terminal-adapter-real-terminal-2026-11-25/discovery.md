---
title: "Discovery - 0000032-terminal-adapter-real-terminal"
summary: "Raw discovery-pass findings: what the orchestrator knew before coaching began."
---
# Discovery - 0000032-terminal-adapter-real-terminal

## Header (all modes)

| Field | Value |
|-------|-------|
| Adoption mode detected | `standard-iterative` |
| Detection signal | Source in `src/` beside `plan/_archive/` |
| Git pre-flight | Branch `feat/0000032-terminal-adapter-real-terminal`, cut by the driver from the initiative branch |
| Skills inbox | empty |
| Track | full |

## Mode Findings

### Standard Iterative

- Current version (`docs/about.md`): `0.12.0`
- Prior features (`plan/_archive/`): 0000001 initial build initiative (2026-11-24) and its steps, including 0000004-terminal-adapter.
- Component map: `src/terminal/` holds the AppleScript adapter, fake, and contract suite. It owns no data.
- Fault sources: `open.applescript` and `list.applescript` join fields with `tab`. `list.applescript` reads each window property in its own Apple event. `Open` in `src/terminal/osascript.go` removes the launcher on a parse failure.
- Baseline from the chart: `list.applescript` takes 29 seconds with 9 windows open.
