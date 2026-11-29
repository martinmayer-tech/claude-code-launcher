---
title: "Discovery - 0000066-tui-piyo-and-waiting"
summary: "Raw discovery-pass findings: what the orchestrator knew before coaching began."
---
# Discovery - 0000066-tui-piyo-and-waiting

## Header (all modes)

| Field | Value |
|-------|-------|
| Adoption mode detected | `standard-iterative` |
| Detection signal | Source in `src/` beside an archive in `plan/_archive/` |
| Git pre-flight | Branch `feat/0000066-tui-piyo-and-waiting`, cut by the driver from the initiative branch. Step 2 merged first. |
| Skills inbox | Empty |
| Track | full |

## Mode Findings

### Standard Iterative

- Current version (`docs/about.md`): `0.20.0`
- Prior features (`plan/_archive/`): 0000065 TUI on Bubble Tea v2, 0000064 standard CLI help, 0000055 TUI animated characters
- Constraining ADRs: none read for this step
- Component map: `tui` draws the screen and calls a `Backend`. `cli` implements the `Backend`. `registry` owns `sessions.json`. `lifecycle` owns the update job and `update.json`.

## Findings for this step

- Backlog entry 0000061 asks for an update key with Piyo, and for a waiting status.
- `Backend` has no `Update`. `cli` already starts an update job through `newLauncher().Start(ctx, KindUpdate)` and the job writes `update.json`, which `lifecycle.ReadStatus` reads.
- The registry knows four statuses: `running`, `window-lost`, `exited`, `unknown`. `Reconcile` decides each from windows and `ps`.
- Claude Code 2.1.332 writes `~/.claude/sessions/{pid}.json` for each live process. The file holds `sessionId`, `status`, and `waitingFor`. The binary lists the status values `busy`, `shell`, `idle`, and `waiting`. Claude Code therefore reports a waiting state.
- `ccl` opens each session with `--session-id {id}` and stores that id in `sessions.json`, so a registry entry can match its Claude Code file by `sessionId`.
- `lifecycle/job.go` snapshot keeps only sessions with status `running`. A new `waiting` status needs the same treatment, or a snapshot drops a session that waits for input.
- `tui` shows sleepy Mochi for `exited`. The `tui` quirks file says the registry has no waiting status.
- The chart row for "Claude Code reports no waiting state" does not apply. The chart approved an additive `waiting` value for `registry` at step 3.
