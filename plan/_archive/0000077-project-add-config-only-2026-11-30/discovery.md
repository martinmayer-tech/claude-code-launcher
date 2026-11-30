---
title: "Discovery - 0000077-project-add-config-only"
summary: "Raw discovery-pass findings: what the orchestrator knew before coaching began."
---
# Discovery - 0000077-project-add-config-only

## Header (all modes)

| Field | Value |
|-------|-------|
| Adoption mode detected | `standard-iterative` |
| Detection signal | Source in `src/` beside an archive in `plan/_archive/` |
| Git pre-flight | Branch `feat/0000077-project-add-config-only`, cut by the driver from the initiative branch. The tree was clean. |
| Skills inbox | Empty |
| Track | full |

## Mode Findings

### Standard Iterative

- Current version (`docs/about.md`): `0.21.0`
- Prior features (`plan/_archive/`): 0000066 Piyo and waiting, 0000065 TUI on Bubble Tea v2, 0000064 standard CLI help
- Constraining ADRs: none read for this step
- Component map: `cli` owns the commands and the help pages. `projects` owns the project store and the trust check. `sessions` owns `Opener.Open`.

## Findings for this step

- Backlog entry 0000072 asks that `ccl project add` check trust and save the project, and open no window.
- `runProjectAdd` in `src/cli/project.go` calls `newOpener()` and `o.Open` after `store.Add`. It prints `Opened session ... in window ...` and returns `sessionId` and `windowId` in the JSON.
- `openFailed` serves only that path. It becomes dead code.
- The `project` summary in `src/cli/project.go:35` and the help pages in `src/cli/help.go` (lines 91 to 98) say that add opens a window.
- The contract line in `src/projects/docs/interface-contract.md:35` says add opens the first session. `src/cli/component.yml:25`, `docs/user-guide.md` (lines 13 and 68 to 75), and the component docs of `cli` also describe the old behaviour.
- The chart fixes the success line: `Added project {name} ({path}). Run 'ccl open {name}' to start a session.` The command exits 0.
- The baseline `go test ./...` passes in every package.
