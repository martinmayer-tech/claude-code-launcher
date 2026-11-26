---
title: "Discovery - 0000035-resume-by-repo-name"
summary: "Raw discovery-pass findings: what the orchestrator knew before coaching began."
---
# Discovery - 0000035-resume-by-repo-name

## Header (all modes)

| Field | Value |
|-------|-------|
| Adoption mode detected | `standard-iterative` |
| Detection signal | Source in `src/` beside an archive in `plan/_archive/` |
| Git pre-flight | Branch `feat/0000035-resume-by-repo-name`, cut from the initiative branch by the driver. Initiative step, so no main sync. |
| Skills inbox | empty |
| Track | `full` |

## Mode Findings

### Standard Iterative

- Current version (`docs/about.md`): `0.12.1`
- Prior features (`plan/_archive/`): 0000014-resume-session (2026-11-23) built `ccl resume` and left `resolveRepo` for a later step. 0000008-repo-catalogue built `repos.Resolve`. 0000032 (2026-11-25) fixed the terminal adapter.
- Constraining ADRs: `0000010-resolve-never-guesses.md` (an ambiguous name is an error, never a guess).
- Component and data-ownership map: `cli` holds the command files. `resume` holds transcripts and sessions. `repos` owns the repo config and the resolver. No component owns new data in this step.
- Backlog entry: 0000027 (`ccl resume` takes a folder path only).
- Repo instructions: `agent-permissions.md` and `grep-tests-before-moving-files.md`. The step moves no file.
- Queue items for step 2: none.
- Pending migrations: none apply.
