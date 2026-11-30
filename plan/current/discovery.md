---
title: "Discovery - 0000080-colourful-tui"
summary: "Raw discovery-pass findings: what the orchestrator knew before coaching began."
---
# Discovery - 0000080-colourful-tui

## Header (all modes)

| Field | Value |
|-------|-------|
| Adoption mode detected | `standard-iterative` |
| Detection signal | Source in `src/` beside an archive in `plan/_archive/` |
| Git pre-flight | Branch `feat/0000080-colourful-tui`, cut by the driver from the initiative branch. The tree was clean. |
| Skills inbox | Empty |
| Track | full |

## Mode Findings

### Standard Iterative

- Current version (`docs/about.md`): `0.24.0`
- Prior features (`plan/_archive/`): 0000079 more animation for the characters, 0000078 project actions and two panes, 0000077 project add saves config only
- Constraining ADRs: none read for this step
- Component map: `tui` owns the model, views, and characters. The `cli` component calls `tui.Run`. No other component changes.

## Findings for this step

- `view.go` holds five package-level styles with fixed 256-colour numbers. `characters.go` holds five pastel styles. `model.go` builds the footer help with fixed dim styles.
- The screen draws `ccl` as a bold title, a blank line, the panes, the status line, and the footer. `paneTop` is 2, and the mouse code reads it.
- `boxStyle` draws every box with a rounded border and no border colour. The selected row shows a bold `> ` marker only. A status shows as plain text.
- `tui.Run(b, in, out, motion)` has no version. `cli.Version` holds it, and `src/cli/tui.go` calls `Run`.
- Bubble Tea v2.2.0 offers `tea.RequestBackgroundColor` and `tea.BackgroundColorMsg` with `IsDark()`. Lip Gloss v2 renders styles with no terminal query.
- Lip Gloss v2 `Render` always writes colour codes. The Bubble Tea writer downsamples them. A model test reads `View().Content`, so the model has to drop colour itself when the environment holds `NO_COLOR`.
- The baseline `go test ./...` passes in every package.
