---
title: "Discovery - 0000050-remote-control-setting"
summary: "Raw discovery-pass findings: what the orchestrator knew before coaching began."
---
# Discovery - 0000050-remote-control-setting

## Header (all modes)

| Field | Value |
|-------|-------|
| Adoption mode detected | `standard-iterative` |
| Detection signal | Source in `src/` beside `plan/_archive/` |
| Git pre-flight | Branch `feat/0000050-remote-control-setting`, cut by the driver from the initiative branch |
| Skills inbox | empty |
| Track | full |

## Mode Findings

### Standard Iterative

- Current version (`docs/about.md`): `0.13.0`
- Prior features (`plan/_archive/`): 0000049-project-config is the newest. It added the `projects` component and `ccl project`.
- Component map: `projects` owns `~/Library/Application Support/ccl/projects/{name}/` and its `path` file. `sessions` opens a session. `resume` reopens one. `registry` owns `sessions.json`. `lifecycle` reopens sessions after `ccl restore`. `hub` starts its own session.
- Fault source: `sessions.Opener.Open` and `resume.Resumer.launch` always pass `--remote-control {name}`. No setting controls it.
- Existing state: `ccl open` still resolves a repo through `repos`. The code finds a project by its folder path, because step 3 changes the argument.
- Constraint: the `go.mod` module has no third-party requirement. Step 2 adds none.
- Queue: no items name step 2.
