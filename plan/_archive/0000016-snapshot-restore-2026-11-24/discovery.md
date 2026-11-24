---
title: "Discovery - 0000016-snapshot-restore"
summary: "Raw discovery-pass findings: what the orchestrator knew before coaching began."
---
# Discovery - 0000016-snapshot-restore

> Raw findings only. Decisions belong in `design.md`.

## Header (all modes)

| Field | Value |
|-------|-------|
| Adoption mode detected | `standard-iterative` |
| Detection signal | `plan/_archive/` holds seven runs, and `src/` holds their source. |
| Git pre-flight | Branch `feat/0000016-snapshot-restore`, cut by the driver from `initiative/0000001-initial-build`. An initiative step skips the main sync question. |
| Skills inbox | empty |
| Track | full |

## Mode Findings

### Standard Iterative

- Current version (`docs/about.md` and `product.yml`): `0.7.0`. The step's minor bump applies at merge. The merge queue sets the version.
- Prior features (`plan/_archive/`): steps 1 to 7 of this initiative, all merged.
- Constraining ADRs:
  - ADR-0000001: Go with the standard library only.
  - ADR-0000002: each command registers from its own `init` function in package `cli`.
  - ADR-0000003: the registry owns `sessions.json`.
  - ADR-0000006: a private launcher script.
  - ADR-0000011: the tty check and the close timeline.
- Components: `cli`, `repos`, `terminal`, `resume`, and `sessions` carry manifests. `registry` carries one too, but `product.yml` does not list it.
- Repo instructions (`ravintio-overrides/instructions/`): standing agent permissions, and a rule to grep the tests before a file move.
- Interfaces this step consumes:
  - `registry.Registry` offers `List`, `Add`, `Update`, `Remove`, and `Reconcile`. `registry.Entry` holds `Name`, `RepoPath`, `SessionID`, `WindowID`, `TTY`, `Status`, and `Hub`.
  - `sessions.Closer.Close` closes one session and marks the entry `exited`. It returns `MethodEnded` for a tty that holds only shells.
  - `resume.Resumer.Resume` reopens one session by id. It refuses with `ErrSessionOpen` when a claude process runs that session.
  - `src/cli/close.go` and `src/cli/resume.go` show how a command wires the real adapters through a swappable variable.
  - `registry.DefaultDir` gives the folder that holds `sessions.json`. The job state file sits beside it.
- Backlog entry 0000017 gives the scope. The chart gives one decision row for this step (`Two steps conflict on the same file`) and one schema row (`lifecycle`, new job state file, additive).
- The initiative queue holds one item, for step 5. No item names step 8.
- No migration is pending.
- Gap: no component owns a job file or a lock. `lifecycle` is new.
- Gap: `registry` writes `sessions.json` with a `flock` lock. `lifecycle` needs its own lock with a pid and a start time, which `flock` does not give.
