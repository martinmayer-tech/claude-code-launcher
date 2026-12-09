---
title: "Discovery - 0000111-show-sessions-ccl-did-not-open"
summary: "Raw discovery-pass findings: what the orchestrator knew before coaching began."
---
# Discovery - 0000111-show-sessions-ccl-did-not-open

> Created at the start of discovery (P0), before the first coaching question, in every adoption mode.
> Raw findings only. Decisions belong in `design.md`, the Q&A audit trail in `build-log.md`.

## Header (all modes)

| Field | Value |
|-------|-------|
| Adoption mode detected | `standard-iterative` |
| Detection signal | Source in `src/` beside an archive in `plan/_archive/` |
| Git pre-flight | `feat/0000111-show-sessions-ccl-did-not-open`, cut by the driver from the initiative branch. A step session asks no merge question. |
| Skills inbox | empty (`ravintio-zero/skills-inbox/` holds no `SKILL.md`) |
| Track | full |

## Mode Findings

### Standard Iterative

- Current version (`docs/about.md`): `0.31.0`. This step bumps minor, so the planned version is `0.32.0`. The merge queue sets the released version.
- Prior features (`plan/_archive/`): the latest is 0000110-clear-exited-sessions (2026-12-09).
- Constraining ADRs: `docs/adr/0000001-go-standard-library-only.md`.
- Component map: the `registry` component owns `sessions.json` and reads `~/.claude/sessions/{pid}.json` for the `waiting` status. The `terminal` component lists windows and offers `Focus`. The `tui` component imports no other component. The `cli` component implements `tui.Backend`.
- Repo instructions: `ravintio-overrides/instructions/` holds `agent-permissions.md` and `grep-tests-before-moving-files.md`.
- Backlog entry pulled in: 0000106-show-sessions-ccl-did-not-open.
- Initiative: 0000102-ccl-sessions-at-a-glance, step 4. Concurrency 3, speed standard.
- Pending migrations: none.
- Key check: this step adds no key. `enter`, `c`, `x`, and `r` already exist in `src/tui/keys.go`.
- Queue: `plan/.initiative-queue/` holds no item for step 4.
