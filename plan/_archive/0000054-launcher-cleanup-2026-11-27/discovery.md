---
title: "Discovery - 0000054-launcher-cleanup"
summary: "Raw discovery-pass findings: what the orchestrator knew before coaching began."
---
# Discovery - 0000054-launcher-cleanup

> Created at the start of discovery (P0), before the first coaching question, in every adoption mode.
> Raw findings only. Decisions belong in `design.md`, the Q&A audit trail in `build-log.md`.

## Header (all modes)

| Field | Value |
|-------|-------|
| Adoption mode detected | `standard-iterative` |
| Detection signal | `docs/about.md` and `plan/_archive/` both exist, with source in `src/` |
| Git pre-flight | `feat/0000054-launcher-cleanup`, cut by the driver from the initiative branch. Working tree clean at start. |
| Skills inbox | empty |
| Track | `light` |

## Mode Findings

### Standard Iterative

- Current version (`docs/about.md`): `0.12.4`
- Prior features (`plan/_archive/`): 0000035 resume by repo name, 0000037 hub reads update status, 0000039 hub supervisor stops (all 2026-11-26)
- Constraining ADRs: ADR 0000019 (a timed-out or cancelled open keeps its launcher, and close finds it by the title uuid)
- Component and data-ownership map: `terminal` owns the launcher scripts in `~/Library/Application Support/ccl/launchers/`. `registry` owns `sessions.json`. `cli` owns the `doctor` checks.

## Findings for this step

- Backlog entry 0000047 holds two faults. Launchers of ended sessions stay on disk. The `claude-auth` doctor detail prints `{`.
- `terminal.writeLauncher` names each file `launcher-{uuid}.sh`. The window title is `ccl:{name}:{uuid}`, so the title carries the uuid.
- `registry.Entry` stores no launcher path or uuid. The chart lists no schema change for step 6, so the step adds no field.
- `terminal.AppleScript.Close` already removes the launcher of a window that `ccl close` closes.
- `registry.Reconcile` judges each entry as `running`, `window-lost`, `exited`, or `unknown`. A failed window list gives `unknown`.
- `system.claudeAuth` in `src/cli/doctor_checks.go` prints `firstLine(out)` of `claude auth status`.
- Baseline: `go test ./...` on the base commit, recorded in `plan/current/baseline-failures.md`.
