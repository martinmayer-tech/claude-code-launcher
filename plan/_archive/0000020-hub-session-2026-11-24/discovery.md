---
title: "Discovery - 0000020-hub-session"
summary: "Raw discovery-pass findings: what the orchestrator knew before coaching began."
---
# Discovery - 0000020-hub-session

> Raw findings only. Decisions belong in `design.md`.

## Header (all modes)

| Field | Value |
|-------|-------|
| Adoption mode detected | `standard-iterative` |
| Detection signal | `plan/_archive/` holds six runs, and `src/` holds their source. |
| Git pre-flight | Branch `feat/0000020-hub-session`, cut by the driver from `initiative/0000001-initial-build`. An initiative step skips the main sync question. |
| Skills inbox | empty |
| Track | full |

## Mode Findings

### Standard Iterative

- Current version (`docs/about.md` and `product.yml`): `0.6.0`. The step's minor bump applies at merge. The merge queue sets the version.
- Prior features (`plan/_archive/`): steps 1, 2, 3, 4, 5, and 7 of this initiative.
- Constraining ADRs:
  - ADR-0000001: Go with the standard library only.
  - ADR-0000002: each command registers from its own `init` function.
  - ADR-0000003: `registry` owns `sessions.json`.
- Components: `cli`, `repos`, `terminal`, `resume`, and `sessions` carry manifests, and `product.yml` lists them. `registry` has a manifest that `product.yml` omits.
- Repo instructions (`ravintio-overrides/instructions/`): standing agent permissions, and a rule to grep the tests before a file move.
- Interfaces this step consumes:
  - `terminal.Terminal.Open` and `Close`, `terminal.NewUUID`, and `terminal.Fake`.
  - `registry.Registry` offers `List`, `Add`, `Update`, and `Remove`. `Entry` already holds a `Hub bool` field. `Add` returns `ErrExists` on a repeated name.
  - `resume.Processes.OnTTY` lists the command lines on a tty. `resume.NewProcesses` returns the `ps` implementation.
  - `registry.DefaultDir` gives `~/Library/Application Support/ccl`.
- Backlog entry 0000021 gives the scope. The chart lists a hub flag on a registry entry as an additive schema change for step 10.
- Registry gap: the `Hub` field and its JSON key `hub` exist in schema version 1, so the step adds no field. The step needs no migration.
- Window gap: no real Terminal window lister exists yet, so the hub tests whether its session runs from the process table on the entry's tty.
- Update status gap: step 9 owns the update status file and has not merged. The hub reads an optional file at `{ccl dir}/update-status.json` and treats a missing file as no status.
- Allowlist gap: step 6 owns `ccl list` and `ccl close`. The allowlist names them as text, so it works once step 6 merges.
- The initiative queue holds one item, for step 5. Step 10 acts on none.
- No migration is pending.
