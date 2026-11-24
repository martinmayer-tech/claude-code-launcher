---
title: "Discovery - 0000022-hub-supervisor"
summary: "Raw discovery-pass findings: what the orchestrator knew before coaching began."
---
# Discovery - 0000022-hub-supervisor

> Raw findings only. Decisions belong in `design.md`.

## Header (all modes)

| Field | Value |
|-------|-------|
| Adoption mode detected | `standard-iterative` |
| Detection signal | `plan/_archive/` holds ten runs, and `src/` holds their source. |
| Git pre-flight | Branch `feat/0000022-hub-supervisor`, cut by the driver from `initiative/0000001-initial-build`. An initiative step skips the main sync question. |
| Skills inbox | empty |
| Track | full |

## Mode Findings

### Standard Iterative

- Current version (`docs/about.md` and `product.yml`): `0.10.0`. The step's minor bump applies at merge. The merge queue sets the version.
- Prior features (`plan/_archive/`): steps 1 to 10 of this initiative.
- Constraining ADRs:
  - ADR-0000001: Go with the standard library only.
  - ADR-0000002: each command registers from its own `init` function.
  - ADR-0000003: `registry` owns `sessions.json`.
  - ADR-0000012: the job file and exactly-once reopen.
  - ADR-0000013: the hub runs under a fixed allowlist.
  - ADR-0000014: a launchd job runs the update and restart.
- Components: `cli`, `repos`, `terminal`, `resume`, `sessions`, `lifecycle`, and `hub` carry manifests, and `product.yml` lists them. `registry` has a manifest that `product.yml` omits.
- Repo instructions (`ravintio-overrides/instructions/`): standing agent permissions, and a rule to grep the tests before a file move.
- Interfaces this step consumes:
  - `hub.Starter.Start` already finds the entry with the hub flag, tests its tty for a `claude` process, and opens or resumes the hub.
  - `lifecycle` owns `job.lock` and `job.json`. The lock method `store.lock` has a lowercase name, so the step exports a lock call.
  - `lifecycle.Runner`, `lifecycle.Cmd`, and `lifecycle.ExecRunner` run `launchctl`. `renderPlist` in `lifecycle` is private and fits the job plist only.
  - `registry.DefaultDir` gives `~/Library/Application Support/ccl`.
- Backlog entry 0000023 gives the scope. The chart lists no schema change for step 11.
- Schema gap: the backoff needs a record of recent starts, and no file holds one. The step adds one file, `hub-health.json`. The chart row for step 11 reads `none`, so the file falls under the chart's unpredicted additive fallback, which reads `pre-approved`.
- Status file gap: the entry says the supervisor writes `hub unhealthy` to the status file. `hub.Start` reads `update-status.json`, and `lifecycle` writes `update.json`. No component writes `update-status.json`. The step writes `hub unhealthy` to its own `hub-health.json` and leaves the update status files alone, because `hub` must not write the update status.
- The initiative queue holds one item, for step 5. Step 11 acts on none.
- No migration is pending.
