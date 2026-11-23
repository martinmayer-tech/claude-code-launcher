---
title: "Discovery - 0000006-session-registry"
summary: "Raw discovery-pass findings: what the orchestrator knew before coaching began."
---
# Discovery - 0000006-session-registry

> Raw findings only. Decisions belong in `design.md`.

## Header (all modes)

| Field | Value |
|-------|-------|
| Adoption mode detected | `standard-iterative` |
| Detection signal | `docs/about.md` holds version 0.1.0 and `plan/_archive/` holds the entry for step 1. Source sits beside the archive. |
| Git pre-flight | Branch `feat/0000006-session-registry`, cut by the driver from `initiative/0000001-initial-build`. The worktree is clean. An initiative step skips the main sync question. |
| Skills inbox | empty |
| Track | full |

## Mode Findings

### Standard Iterative

- Current version (`docs/about.md`): `0.1.0`. The charted minor bump releases `0.2.0` at merge, and the merge queue writes it.
- Prior features (`plan/_archive/`): 0000002-scaffold-and-gates (2026-11-23). It added the Go module, the `cli` component, the command and doctor registries, and the macOS CI gates.
- Constraining ADRs: 0000001 (standard library only, no `require` line in `go.mod`) and 0000002 (commands register themselves from `init`).
- Component and data-ownership map (`docs/component-registry.md`): one component, `cli`, which owns no data. This step adds `registry`, the first data owner.
- Repo instructions (`ravintio-overrides/instructions/`): standing agent permissions, and a rule to grep the tests before a file move.
- Go library standards (`ravintio-overrides/library-standards/go/`): standard library only, table-driven tests, 80% statement coverage, and the six local gates.
- Toolchain: Go 1.27.4 is on the machine.
- Backlog entry 0000007 gives the scope. The chart gives one decision row for this step and the schema row for `sessions.json` (additive, pre-approved).
- The chart lists no dependency for step 3. The registry uses `syscall.Flock` from the standard library.
