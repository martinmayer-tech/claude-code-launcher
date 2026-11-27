---
title: "Discovery - 0000049-project-config"
summary: "Raw discovery-pass findings: what the orchestrator knew before coaching began."
---
# Discovery - 0000049-project-config

## Header (all modes)

| Field | Value |
|-------|-------|
| Adoption mode detected | `standard-iterative` |
| Detection signal | Source in `src/` beside `plan/_archive/` |
| Git pre-flight | Branch `feat/0000049-project-config`, cut by the driver from the initiative branch |
| Skills inbox | empty |
| Track | full |

## Mode Findings

### Standard Iterative

- Current version (`docs/about.md`): `0.12.4`
- Prior features (`plan/_archive/`): 0000008-repo-catalogue, 0000010-open-session, 0000035-resume-by-repo-name, and 0000039-hub-supervisor-stops.
- Component map: `repos` owns `~/.ccl/repos.json` and the root scan. `registry` owns `sessions.json` and `DefaultDir`, which returns `~/Library/Application Support/ccl`. `sessions` opens a session through `Opener.Open`. `cli` registers each command.
- Fault source: `ccl open` resolves a name through `repos` and opens any folder that holds `.git`. No code reads `~/.claude.json` or checks folder trust.
- Existing state: `sessions.Opener.Open` always launches with Remote Control. Step 2 changes that.
- Constraint: the `go.mod` module has no third-party requirement. Step 1 adds none.
- Queue: no items name step 1.
