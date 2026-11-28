---
title: "Discovery - 0000055-tui-animated-characters"
summary: "Raw discovery-pass findings: what the orchestrator knew before coaching began."
---
# Discovery - 0000055-tui-animated-characters

> Created at the start of discovery (P0), before the first coaching question, in every adoption mode.
> Raw findings only. Decisions belong in `design.md`, the Q&A audit trail in `build-log.md`.
> Unreadable signal: say so, and coaching proceeds.

## Header (all modes)

| Field | Value |
|-------|-------|
| Adoption mode detected | `standard-iterative` |
| Detection signal | Source in `src/` beside archives in `plan/_archive/` |
| Git pre-flight | Branch `feat/0000055-tui-animated-characters`, cut by the initiative driver from `initiative/0000041-projects-and-tui`. Steps 1 to 4 and 6 merged. |
| Skills inbox | Empty (`ravintio-zero/skills-inbox/` holds no `SKILL.md`) |
| Track | `full` |

## Mode Findings

### Standard Iterative

- Current version (`docs/about.md`, `product.yml`): `0.16.0`. Step bump is minor.
- Prior features (`plan/_archive/`): 0000049 project config, 0000050 Remote Control setting, 0000051 repo search removal, 0000052 session TUI, 0000054 launcher cleanup.
- Constraining ADRs: ADR-0000001 (Go standard library only) as amended by ADR-0000028 for `bubbletea`, `lipgloss`, and `bubbles`. ADR-0000027 fixes the `Backend` interface. ADR-0000023 to ADR-0000026 own projects, trust, and Remote Control.
- Component and data-ownership map: `tui` owns the model, keys, and views and no data. `projects` owns project config under `~/Library/Application Support/ccl/projects/`. `cli` wires the backend and owns the commands.
- Backlog entry: `0000048-tui-animated-characters`. Three conditions apply. Tick messages give the expected frame sequence for each state. With `--no-motion` the model schedules no tick. Every frame of a character has the same column width, as `go-runewidth` measures it.
- Session statuses in the registry: `running`, `window-lost`, `exited`, `unknown`. No status means waiting for input.
- The TUI has no update key, so no TUI state means an update runs.
- `go-runewidth` v0.19.0 sits in `go.mod` as an indirect module and no repo package imports it.
- `harmonica` is not in `go.mod`. A frame list gives every motion in the cast, so the step adds no module.
- Queue: `plan/.initiative-queue/` holds one item, `resume-uses-repo-names`, and it names step 5.
- Chart decisions: six rows name step 7 (see the build log).
- Baseline: recorded in `plan/current/baseline-failures.md`.
