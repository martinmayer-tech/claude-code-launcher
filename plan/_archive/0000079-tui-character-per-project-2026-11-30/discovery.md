---
title: "Discovery - 0000079-tui-character-per-project"
summary: "Raw discovery-pass findings: what the orchestrator knew before coaching began."
---
# Discovery - 0000079-tui-character-per-project

## Header (all modes)

| Field | Value |
|-------|-------|
| Adoption mode detected | `standard-iterative` |
| Detection signal | Source in `src/` beside an archive in `plan/_archive/` |
| Git pre-flight | Branch `feat/0000079-tui-character-per-project`, cut by the driver from the initiative branch. The tree was clean. |
| Skills inbox | Empty |
| Track | full |

## Mode Findings

### Standard Iterative

- Current version (`docs/about.md`): `0.23.0`
- Prior features (`plan/_archive/`): 0000078 project actions and two panes, 0000077 project add saves config only, 0000066 Piyo and waiting
- Constraining ADRs: none read for this step
- Component map: `tui` owns the model, views, and characters. No other component changes.

## Findings for this step

- The queue item `step-3-more-animation` replaces the chart scope. The step animates the existing characters and draws bigger sprites. It adds no character and no character per project.
- `src/tui/characters.go` holds each character as a list of one-line frames. Mochi happy has 2 frames, sleepy 3, dizzy 2, and exited 1. Hamu, Piyo, and the wave have 3 or 4 frames.
- `sessionCharacter(status)` picks a character from the status alone. `view.go` draws it in a column of fixed width, and `model.go` runs the animation tick, the blink tick, the wave, and the hatch.
- The right pane has no sprite. The step adds one above the session details.
- `ccl motion off` sets `motion` false, which stops every timer.
- `~/go/bin/freeze` renders captured frames to PNG for the PR. `capture_test.go` holds the captured states.
- The baseline `go test ./...` runs in the background. The result goes to `plan/current/baseline-failures.md`.
