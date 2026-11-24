---
title: "Discovery - 0000024-install-doctor-guide"
summary: "Raw discovery-pass findings: what the orchestrator knew before coaching began."
---
# Discovery - 0000024-install-doctor-guide

> Raw findings only. Decisions belong in `design.md`.

## Header (all modes)

| Field | Value |
|-------|-------|
| Adoption mode detected | `standard-iterative` |
| Detection signal | `plan/_archive/` holds eleven runs, and `src/` holds their source. |
| Git pre-flight | Branch `feat/0000024-install-doctor-guide`, cut by the driver from `initiative/0000001-initial-build`. An initiative step skips the main sync question. |
| Skills inbox | empty |
| Track | full |

## Mode Findings

### Standard Iterative

- Current version (`docs/about.md` and `product.yml`): `0.11.0`. The step's minor bump applies at merge. The merge queue sets the version.
- Prior features (`plan/_archive/`): steps 1 to 11 of this initiative.
- Constraining ADRs:
  - ADR-0000001: Go with the standard library only.
  - ADR-0000002: each command registers from its own `init` function.
  - ADR-0000013: the hub runs under a fixed allowlist. The allowlist denies `install` and `uninstall`.
  - ADR-0000014: a launchd job runs the update and restart.
  - ADR-0000015: the supervisor backs off and takes the job lock.
- Components: `cli`, `repos`, `terminal`, `resume`, `sessions`, `lifecycle`, and `hub` carry manifests, and `product.yml` lists them.
- Repo instructions: standing agent permissions, and a rule to grep the tests before a file move.
- Interfaces this step consumes:
  - `hub.Install(dir)` writes the hub folder files. `hub.Agent` installs and removes the supervisor launch agent.
  - `lifecycle.Launcher`, `lifecycle.Runner`, and `lifecycle.ExecRunner` run `launchctl`. `lifecycle.JobOpen` reports an open job.
  - `terminal.AppleScript` opens, lists, and closes windows. `terminal.ErrPermission` marks a missing Automation grant.
  - `registry.DefaultDir` gives `~/Library/Application Support/ccl`.
  - `cli.Check` and `cli.RegisterCheck` hold the doctor checks. Only the `platform` check exists. Its result is a bool and a detail.
- Backlog entry 0000025 gives the scope. The chart lists no schema change for step 12.
- Decision row for step 12: `ccl install` triggers the Automation prompt from each context. `ccl doctor` probes Terminal from a Terminal window, the hub's Bash tool, and a launchd job. It reports `ok` or `fail` for each, with a fix. The human runs `ccl doctor` at the MacBook after delivery.
- Gap: the chart row says `ok` or `fail` for the Terminal probes. The backlog entry says each check reports `ok`, `warn`, or `fail`. The step reports all three levels and uses `ok` or `fail` for the three Terminal probes.
- Gap: the entry names no install path. The step picks `~/.local/bin/ccl`.
- Gap: Remote Control availability and the Terminal window-restore setting have no documented command. The step chooses one command for each and records the choice in an ADR.
- No migration is pending. The initiative queue is empty.
