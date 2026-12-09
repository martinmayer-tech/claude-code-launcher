---
title: "Discovery - 0000112-project-add-offers-the-trust-prompt"
summary: "Raw discovery-pass findings: what the orchestrator knew before coaching began."
---
# Discovery - 0000112-project-add-offers-the-trust-prompt

> Created at the start of discovery (P0), before the first coaching question, in every adoption mode.
> Raw findings only. Decisions belong in `design.md`, the Q&A audit trail in `build-log.md`.

## Header (all modes)

| Field | Value |
|-------|-------|
| Adoption mode detected | `standard-iterative` |
| Detection signal | Source in `src/` beside an archive in `plan/_archive/` |
| Git pre-flight | `feat/0000112-project-add-offers-the-trust-prompt`, cut by the driver from the initiative branch. A step session asks no merge question. |
| Skills inbox | empty (`ravintio-zero/skills-inbox/` holds no `SKILL.md`) |
| Track | full |

## Mode Findings

### Standard Iterative

- Current version (`docs/about.md`): `0.32.0`. This step bumps patch, so the planned version is `0.32.1`. The merge queue sets the released version.
- Prior features (`plan/_archive/`): the latest is 0000111-show-sessions-ccl-did-not-open (2026-12-09).
- Constraining ADRs: `docs/adr/0000001-go-standard-library-only.md`, `docs/adr/0000024-trust-check-reads-claude-json-fail-closed.md`, `docs/adr/0000027-tui-talks-to-a-backend-interface.md`.
- Component map: `projects` owns `CheckTrusted`. `terminal` opens windows that run a launcher. `sessions.Opener` runs `claude` with the same call. `cli` implements `tui.Backend` and owns `project add`.
- Repo instructions: `ravintio-overrides/instructions/` holds `agent-permissions.md` and `grep-tests-before-moving-files.md`.
- Backlog entry pulled in: 0000107-project-add-offers-the-trust-prompt.
- Initiative: 0000102-ccl-sessions-at-a-glance, step 5. Concurrency 3, speed standard.
- Pending migrations: none.
- Key check: this step adds no key. `enter` already exists in `src/tui/keys.go`.
- Queue: `plan/.initiative-queue/` holds no item for step 5.
