---
title: "Discovery - 0000065-tui-bubbletea-v2"
summary: "Raw discovery-pass findings: what the orchestrator knew before coaching began."
---
# Discovery - 0000065-tui-bubbletea-v2

> Created at the start of discovery (P0), before the first coaching question, in every adoption mode.
> Raw findings only. Decisions belong in `design.md`, the Q&A audit trail in `build-log.md`.
> Unreadable signal: say so, and coaching proceeds.

## Header (all modes)

| Field | Value |
|-------|-------|
| Adoption mode detected | `standard-iterative` |
| Detection signal | Source in `src/` beside archives in `plan/_archive/` |
| Git pre-flight | Branch `feat/0000065-tui-bubbletea-v2`, cut by the initiative driver from `initiative/0000063-cli-help-and-tui-v2`. Step 2 of 3. |
| Skills inbox | Empty (`ravintio-zero/skills-inbox/` holds no `SKILL.md`) |
| Track | `full` |

## Mode Findings

### Standard Iterative

- Current version (`docs/about.md`, `product.yml`): `0.19.0`. Step bump is minor, so the planned version is `0.20.0`.
- Prior features (`plan/_archive/`): 0000049 to 0000055, 0000064 (standard CLI help, step 1).
- Constraining ADRs: ADR-0000001 (Go standard library only) as amended by ADR-0000028 for the Charm modules. ADR-0000027 fixes the TUI `Backend` interface.
- Component map: `tui` owns the Bubble Tea model, keys, views, and characters in `src/tui/`. `cli` starts it through `src/cli/tui.go` and `src/cli/tui_backend.go`. `install` places and signs the binary.
- Backlog entry: `0000060-terminal-query-delays-every-ccl-command`. Package `init` in `bubbletea` v1.3.10 calls `lipgloss.HasDarkBackground()`. Every `ccl` command that writes to a terminal then waits up to 5 seconds for an OSC 11 answer.
- Imports today: `github.com/charmbracelet/bubbletea` v1.3.10, `lipgloss` v1.1.0, `bubbles` v1.0.0. The step moves them to `charm.land/bubbletea/v2`, `charm.land/lipgloss/v2`, and `charm.land/bubbles/v2`.
- Queue: `plan/.initiative-queue/` holds no item for step 2.
- Chart decisions: eleven rows name step 2 (see the build log). One row makes `ccl-tui` a second binary if v2 still queries the terminal.
- Tools: `golangci-lint` exists on the path. `freeze` installs with `brew install charmbracelet/tap/freeze`, as the chart row says.
- Baseline: `go test ./...` passes on the base commit. The result goes to `plan/current/baseline-failures.md`.
