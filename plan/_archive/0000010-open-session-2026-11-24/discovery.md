---
title: "Discovery - 0000010-open-session"
summary: "Raw discovery-pass findings: what the orchestrator knew before coaching began."
---
# Discovery - 0000010-open-session

> Raw findings only. Decisions belong in `design.md`.

## Header (all modes)

| Field | Value |
|-------|-------|
| Adoption mode detected | `standard-iterative` |
| Detection signal | `plan/_archive/` holds five runs, and `src/` holds their source. |
| Git pre-flight | Branch `feat/0000010-open-session`, cut by the driver from `initiative/0000001-initial-build`. An initiative step skips the main sync question. |
| Skills inbox | empty |
| Track | full |

## Mode Findings

### Standard Iterative

- Current version (`docs/about.md` and `product.yml`): `0.5.0`. The step's minor bump applies at merge. The merge queue sets the version.
- Prior features (`plan/_archive/`): steps 1, 2, 3, 4, and 7 of this initiative, all merged on 2026-11-23 and 2026-11-24.
- Constraining ADRs: ADR-0000001 (Go with the standard library only) and ADR-0000002 (each command registers from its own `init` function in package `cli`).
- Components: `cli`, `repos`, `terminal`, and `resume` carry manifests. The `registry` component exists in `src/registry/` with a manifest but `product.yml` does not list it.
- Repo instructions (`ravintio-overrides/instructions/`): standing agent permissions, and a rule to grep the tests before a file move.
- Interfaces this step consumes:
  - `terminal.Terminal.Open` takes `OpenRequest{Name, Dir, Command, Args}` and returns a `Window`. `terminal.NewUUID` makes a version 4 UUID. `terminal.Fake` serves tests.
  - `registry.Registry` offers `List`, `Add`, `Update`, and `Remove`. `Add` returns `ErrExists` on a repeated name.
  - `repos.Load`, `repos.List`, and `repos.Resolve` find a repo by short name.
  - `src/cli/resume.go` holds `repoFromPath`, which expands `~` and checks that a folder exists.
- Backlog entry 0000011 gives the scope. The chart gives three decision rows for this step and no schema change.
- The initiative queue holds one item for step 5, `resume-uses-repo-names`. Commit 764fc62 filed it as backlog entry 0000027.
- No migration is pending.
- Registry gap: `sessions.json` owns a `Hub` flag and a status field. `ccl open` writes `running` and leaves `Hub` false.
- Folder-trust gap: Claude Code keeps no readable trust state, so `ccl open` cannot check it.
