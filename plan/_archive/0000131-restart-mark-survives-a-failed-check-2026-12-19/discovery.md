---
title: "Discovery - 0000131-restart-mark-survives-a-failed-check"
summary: "Raw discovery-pass findings: what the orchestrator knew before coaching began."
---
# Discovery - 0000131-restart-mark-survives-a-failed-check

## Header (all modes)

| Field | Value |
|-------|-------|
| Adoption mode detected | `standard-iterative` |
| Detection signal | `source in src/ beside an archive in plan/_archive/` |
| Git pre-flight | `feat/0000131-restart-mark-survives-a-failed-check, cut by the initiative driver from the initiative branch` |
| Skills inbox | `empty (ravintio-zero/skills-inbox/ has no SKILL.md)` |
| Track | `light` |

## Mode Findings

### Standard Iterative

- Current version (`product.yml`, `docs/about.md`): `0.36.3`. The step bump is patch, so the planned version is `0.36.4`. The merge queue sets the released version.
- Prior features (`plan/_archive/`): 0000130 resumed sessions show once, 0000132 close skips a reused tty, 0000133 wide project names fit the row. Component `registry` was last touched by 0000130.
- Constraining ADRs: ADR 0045 (mark sessions by boot time) concerns the restart mark.
- Component map: `registry` owns `sessions.json` and the reconcile rules in `src/registry/reconcile.go`.
- Backlog entry: `0000127-failed-first-check-loses-the-restart-mark`, pulled in by the initiative row.
- Queue: `plan/.initiative-queue/` has no item for step 2.
- Repo instructions: `ravintio-overrides/instructions/agent-permissions.md` and `grep-tests-before-moving-files.md`. The step moves no file.
- Pending migrations: none.
- Product id: `claude-code-launcher`.

## Finding

`Reconcile` stores `unknown` when the window list or `ps` fails, and stamps `updatedAt` with the current time. A later change to `exited` sets `endedAtRestart` only when the stored status is live or `window-lost`, and only when `updatedAt` is before the boot. After a reboot the first check can fail. The stored status is then `unknown`, and the mark never appears.
