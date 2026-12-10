---
title: "Discovery - 0000122-project-groups"
summary: "Raw discovery-pass findings: what the orchestrator knew before coaching began."
---
# Discovery - 0000122-project-groups

## Header (all modes)

| Field | Value |
|-------|-------|
| Adoption mode detected | `standard-iterative` |
| Detection signal | Source in `src/` beside an archive in `plan/_archive/` |
| Git pre-flight | `feat/0000122-project-groups`, cut by the driver from the initiative branch. A step session asks no merge question. |
| Skills inbox | empty |
| Track | full |

## Mode Findings

### Standard Iterative

- Current version (`docs/about.md`): `0.32.1`. This step bumps minor, so the planned version is `0.33.0`. The merge queue sets the released version.
- Prior features (`plan/_archive/`): the latest is 0000112-project-add-offers-the-trust-prompt (2026-12-09).
- Constraining ADRs: `docs/adr/0000001-go-standard-library-only.md`, `docs/adr/0000023-projects-component-owns-project-config.md`, `docs/adr/0000026-project-list-is-the-only-source-of-folders.md`.
- Component map: `projects` owns the project folders. `cli` owns the commands and calls `sessions.Opener` to open one session. The TUI renames and removes projects through `projects.Store`.
- Repo instructions: the agent permissions and the rule to grep the tests before a file move.
- Initiative: 0000114-ccl-knows-where-work-stands, step 4. Concurrency 3, speed standard.
- Pending migrations: none.
- Queue: `plan/.initiative-queue/` holds no item for step 4.
