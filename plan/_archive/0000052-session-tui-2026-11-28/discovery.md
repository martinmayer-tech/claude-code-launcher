---
title: "Discovery - 0000052-session-tui"
summary: "Raw discovery-pass findings: what the orchestrator knew before coaching began."
---
# Discovery - 0000052-session-tui

> Created at the start of discovery (P0), before the first coaching question, in every adoption mode.
> Raw findings only. Decisions belong in `design.md`, the Q&A audit trail in `build-log.md`.
> Unreadable signal: say so, and coaching proceeds.

## Header (all modes)

| Field | Value |
|-------|-------|
| Adoption mode detected | `standard-iterative` |
| Detection signal | Source in `src/` beside archives in `plan/_archive/` |
| Git pre-flight | Branch `feat/0000052-session-tui`, cut by the initiative driver from `initiative/0000041-projects-and-tui`. Step 3 merged as #36. |
| Skills inbox | Empty (`ravintio-zero/skills-inbox/` holds no `SKILL.md`) |
| Track | `full` |

## Mode Findings

### Standard Iterative

- Current version (`docs/about.md`, `product.yml`): `0.15.0`. Step bump is minor.
- Prior features (`plan/_archive/`): 0000049 project config, 0000050 Remote Control setting, 0000051 repo search removal, 0000054 launcher cleanup.
- Constraining ADRs: ADR-0000001 (Go standard library only) forbids a third-party module. Initiative 0000041 approved `bubbletea` v1.3.10, `lipgloss` v1.1.0, and `bubbles` v1.0.0 for this step. The step supersedes ADR-0000001 in part. ADR-0000023 to ADR-0000026 own projects, trust, and Remote Control.
- Component and data-ownership map: `cli` owns the commands and holds no state. `projects` owns project config. `registry` owns `sessions.json`. `sessions` opens and closes. `resume` lists and resumes past sessions. `lifecycle` owns snapshot and restore. `terminal` drives Terminal windows.
- Duplicate ADR number: `docs/adr` holds two files that start `0000023`. `docs/adr/.next-id` reads `0000027`.
- Backlog entry: `0000044-session-tui`. Two conditions apply. A model test with fakes sees the matching open and close calls. `ccl` with no arguments opens the TUI, and `ccl --help` still prints help.
- Queue: `plan/.initiative-queue/` holds no item for step 4.
- Chart decisions: seven rows name step 4 (see the build log).
- Network: `go get github.com/charmbracelet/bubbletea@v1.3.10` resolves in a scratch module.
- Baseline: `go test ./...` passes on every package. `baseline-failures.md` records none.
