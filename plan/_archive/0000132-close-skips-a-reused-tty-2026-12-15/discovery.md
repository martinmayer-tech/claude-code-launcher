---
title: "Discovery - 0000132-close-skips-a-reused-tty"
summary: "Raw discovery-pass findings: what the orchestrator knew before coaching began."
---
# Discovery - 0000132-close-skips-a-reused-tty

## Header (all modes)

| Field | Value |
|-------|-------|
| Adoption mode detected | `standard-iterative` |
| Detection signal | `source in src/ beside an archive in plan/_archive/` |
| Git pre-flight | `feat/0000132-close-skips-a-reused-tty, cut by the initiative driver from the initiative branch` |
| Skills inbox | `empty (ravintio-zero/skills-inbox/ has no SKILL.md)` |
| Track | `light` |

## Mode Findings

### Standard Iterative

- Current version (`product.yml`, `docs/about.md`): `0.36.0`. The step bump is patch, so the planned version is `0.36.1`. The merge queue sets the released version.
- Prior features (`plan/_archive/`): 0000121 reopen sessions after a restart, 0000122 project groups, 0000123 coverage gate refuses a terminal. Component `sessions` is at `0.8.0`, last touched by 0000110.
- Constraining ADRs: none name `Closer.Close`. ADR 0045 (mark sessions by boot time) concerns the registry.
- Component map: `sessions` owns the close timeline in `src/sessions/close.go`. It owns no data. The registry owns `sessions.json`.
- Backlog entry: `0000126-close-can-hit-a-reused-tty`, pulled in by the initiative row.
- Queue: `plan/.initiative-queue/` has no item for step 3.
- Repo instructions: `ravintio-overrides/instructions/agent-permissions.md` and `grep-tests-before-moving-files.md`. Both match the project `CLAUDE.md`. The step moves no file.
- Pending migrations: none.
- Product id: `claude-code-launcher`.

## Finding

`findWindow` in `src/sessions/close.go` matches a window to an entry by tty first. An exited entry keeps its old tty. macOS reuses a tty name after a reboot, so a new shell window can hold it. `verify` passes a tty that holds only shells. `Close` then closes the shell window.
