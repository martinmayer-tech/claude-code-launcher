---
title: "Discovery - 0000109-waiting-sessions-stand-out"
summary: "Raw discovery-pass findings: what the orchestrator knew before coaching began."
---
# Discovery - 0000109-waiting-sessions-stand-out

> Created at the start of discovery (P0), before the first coaching question, in every adoption mode.
> Raw findings only. Decisions belong in `design.md`, the Q&A audit trail in `build-log.md`.

## Header (all modes)

| Field | Value |
|-------|-------|
| Adoption mode detected | `standard-iterative` |
| Detection signal | Source in `src/` beside an archive in `plan/_archive/` |
| Git pre-flight | `feat/0000109-waiting-sessions-stand-out`, cut by the driver from the initiative branch. A step session asks no merge question. |
| Skills inbox | empty (`ravintio-zero/skills-inbox/` holds no `SKILL.md`) |
| Track | full |

## Mode Findings

### Standard Iterative

- Current version (`docs/about.md`): `0.29.0`. This step bumps minor, so the planned version is `0.30.0`. The merge queue sets the released version.
- Prior features (`plan/_archive/`): the latest is 0000108-enter-brings-a-live-session-forward (2026-12-09).
- Constraining ADRs: `docs/adr/0000001-go-standard-library-only.md`, `docs/adr/0000005-fixed-applescript-files-with-argv.md`, and `docs/adr/0000037-projects-owns-the-projects-folder-setting.md`.
- Component map: the `projects` component owns the `motion` file and gains the `notify` file. The `tui` component imports no other component and runs no process. The `cli` component implements `tui.Backend`.
- Repo instructions: `ravintio-overrides/instructions/` holds `agent-permissions.md` and `grep-tests-before-moving-files.md`.
- Backlog entry pulled in: 0000104-waiting-sessions-stand-out.
- Initiative: 0000102-ccl-sessions-at-a-glance, step 2. Concurrency 3, speed standard.
- Pending migrations: none.
- Key check: this step adds no key. `ccl notify` is a command, so no key clashes.
