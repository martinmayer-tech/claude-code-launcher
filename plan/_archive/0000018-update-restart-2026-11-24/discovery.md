---
title: "Discovery - 0000018-update-restart"
summary: "Raw discovery-pass findings: what the orchestrator knew before coaching began."
---
# Discovery - 0000018-update-restart

> Raw findings only. Decisions belong in `design.md`.

## Header (all modes)

| Field | Value |
|-------|-------|
| Adoption mode detected | `standard-iterative` |
| Detection signal | `plan/_archive/` holds eight runs, and `src/` holds their source. |
| Git pre-flight | Branch `feat/0000018-update-restart`, cut by the driver from `initiative/0000001-initial-build`. An initiative step skips the main sync question. |
| Skills inbox | empty |
| Track | full |

## Mode Findings

### Standard Iterative

- Current version (`docs/about.md` and `product.yml`): `0.8.0`. The step's minor bump applies at merge. The merge queue sets the version.
- Prior features (`plan/_archive/`): steps 1 to 8 of this initiative, all merged.
- Constraining ADRs:
  - ADR-0000001: Go with the standard library only.
  - ADR-0000002: each command registers from its own `init` function in package `cli`.
  - ADR-0000004: atomic write under a lock.
  - ADR-0000006: a private launcher script.
  - ADR-0000012: the job file and the exactly-once reopen.
- Components: `cli`, `repos`, `terminal`, `resume`, `sessions`, and `lifecycle` carry manifests. `registry` carries one too, but `product.yml` does not list it.
- Repo instructions (`ravintio-overrides/instructions/`): standing agent permissions, and a rule to grep the tests before a file move.
- Interfaces this step consumes:
  - `lifecycle.Job` offers `Snapshot`, `Restore`, and `Run` over a `job.json` and a `job.lock`. `Snapshot` skips every entry with the `Hub` flag. `Restore` reopens sessions in list order.
  - `registry.Entry` already holds a `Hub` flag. `registry.DefaultDir` gives the folder that holds `sessions.json` and `job.json`.
  - `src/cli/snapshot.go` shows how a command wires the real adapters through the swappable `newJob` variable.
  - `cli.Register` takes a `Command` with a name, a summary, and a run function. It has no way to hide a command from `ccl --help`.
- Backlog entry 0000019 gives the scope. The chart gives three decision rows for this step and one schema row (`lifecycle`, new update status file, additive).
- The initiative queue holds no item that names step 9. No migration is pending.
- Gap: no component runs a one-shot launchd job, finds a Homebrew cask, or reads `claude --version`.
- Gap: the snapshot skips the hub and the reopen has no order. The update must close the hub and reopen it last.
- Gap: `Session` in `job.json` has no `hub` field, so a job file cannot tell the restore which session to reopen last.
