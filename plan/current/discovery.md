---
title: "Discovery - 0000090-project-names-from-path"
summary: "Raw discovery-pass findings: what the orchestrator knew before coaching began."
---
# Discovery - 0000090-project-names-from-path

## Header (all modes)

| Field | Value |
|-------|-------|
| Adoption mode detected | `standard-iterative` |
| Detection signal | Source in `src/` beside an archive in `plan/_archive/` |
| Git pre-flight | Branch `feat/0000090-project-names-from-path`, cut by the driver from the initiative branch. The tree was clean. |
| Skills inbox | Empty |
| Track | full |

## Mode Findings

### Standard Iterative

- Current version (`docs/about.md`): `0.25.0`
- Prior features (`plan/_archive/`): 0000080 colourful TUI, 0000079 character per project, 0000078 TUI project actions
- Constraining ADRs: the Go library standards allow no new runtime module without an approval
- Component map: `cli` owns the commands and help pages. `projects` owns the project folders and the settings file beside them. `tui` draws the screen and imports no other component.

## Findings for this step

- `addProject` in `src/cli/project.go` sets the default name to `filepath.Base(folder)`.
- The TUI offers its own default in `defaultName` in `src/tui/prompt.go`, which also takes the last path part.
- `tui.Backend` has no call that returns a default name.
- `projects.Store` keeps the `motion` file beside the `projects/` folder. The chart approves a `root` file in the same place.
- Retrospective 0000080 left one change open, backlog entry 0000085. Step 3 of this initiative takes it.
