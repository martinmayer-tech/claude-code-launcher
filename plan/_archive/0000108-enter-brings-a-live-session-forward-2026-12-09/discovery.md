---
title: "Discovery - 0000108-enter-brings-a-live-session-forward"
summary: "Raw discovery-pass findings: what the orchestrator knew before coaching began."
---
# Discovery - 0000108-enter-brings-a-live-session-forward

> Created at the start of discovery (P0), before the first coaching question, in every adoption mode.
> Raw findings only. Decisions belong in `design.md`, the Q&A audit trail in `build-log.md`.

## Header (all modes)

| Field | Value |
|-------|-------|
| Adoption mode detected | `standard-iterative` |
| Detection signal | Source in `src/` beside an archive in `plan/_archive/` |
| Git pre-flight | `feat/0000108-enter-brings-a-live-session-forward`, cut by the driver from the initiative branch. The agent confirms no merge question in a step session. |
| Skills inbox | empty (`ravintio-zero/skills-inbox/` holds no `SKILL.md`) |
| Track | full |

## Mode Findings

### Standard Iterative

- Current version (`docs/about.md`): `0.28.0`. This step bumps minor, so the planned version is `0.29.0`. The merge queue sets the released version.
- Prior features (`plan/_archive/`): latest are 0000099-sessions-match-by-session-id, 0000100-copy-and-paste-in-the-tui, and 0000101-fix-the-stale-chart-link (all 2026-12-07).
- Constraining ADRs: `docs/adr/0000001-go-standard-library-only.md` and `docs/adr/0000005-fixed-applescript-files-with-argv.md` apply to the new AppleScript file.
- Component map: the `terminal` component owns Terminal windows. The `tui` component imports no other component and runs no process. The `cli` component implements `tui.Backend`.
- Repo instructions: `ravintio-overrides/instructions/` holds `agent-permissions.md` and `grep-tests-before-moving-files.md`.
- Backlog entry pulled in: 0000103-enter-brings-a-live-session-forward.
- Initiative: 0000102-ccl-sessions-at-a-glance, step 1. Concurrency 3, speed standard.
- Pending migrations: none. The ledger marks 0001 to 0009 done.
