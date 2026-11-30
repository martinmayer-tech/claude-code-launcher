---
title: "Discovery - 0000078-tui-project-actions"
summary: "Raw discovery-pass findings: what the orchestrator knew before coaching began."
---
# Discovery - 0000078-tui-project-actions

## Header (all modes)

| Field | Value |
|-------|-------|
| Adoption mode detected | `standard-iterative` |
| Detection signal | Source in `src/` beside an archive in `plan/_archive/` |
| Git pre-flight | Branch `feat/0000078-tui-project-actions`, cut by the driver from the initiative branch. The tree was clean. |
| Skills inbox | Empty |
| Track | full |

## Mode Findings

### Standard Iterative

- Current version (`docs/about.md`): `0.22.0`
- Prior features (`plan/_archive/`): 0000077 project add saves config only, 0000066 Piyo and waiting, 0000065 TUI on Bubble Tea v2
- Constraining ADRs: none read for this step
- Component map: `tui` owns the model, keys, and views. `projects` owns the project store. `cli` owns the commands and implements `tui.Backend`.

## Findings for this step

- Backlog entry 0000073 asks for a two-pane TUI with project keys, a filter, a help view, and mouse support.
- `src/tui/model.go` holds one model with three focus values: projects, sessions, and past sessions. Only `o` and `r` act on a project.
- `src/tui/view.go` draws a projects box above a sessions box. The footer shows every key.
- `tui.Backend` in `src/tui/backend.go` has no add, remove, rename, or Remote Control call. The `cli` component implements it in `src/cli/tui_backend.go`.
- `projects.Store` has `Add`, `Get`, `List`, `Remove`, and `SetRemoteControl`. It has no rename call.
- `ccl project` has `add`, `list`, `remove`, and `set`. It has no `rename`.
- Charm modules already in `go.mod`: `bubbletea/v2`, `bubbles/v2`, `lipgloss/v2`. The `textinput` package of `bubbles/v2` imports `github.com/atotto/clipboard`, which `go.sum` lacks. The step builds its own text field instead.
- `~/go/bin/freeze` renders captured frames to PNG for the PR.
- The chart fixes the layout, keys, rename, filter, mouse, and image decisions in `## Decisions`.
- The baseline `go test ./...` runs in the background. The result goes to `plan/current/baseline-failures.md`.
