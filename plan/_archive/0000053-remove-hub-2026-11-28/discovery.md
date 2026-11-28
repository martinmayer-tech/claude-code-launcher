---
title: "Discovery - 0000053-remove-hub"
summary: "Raw discovery-pass findings: what the orchestrator knew before coaching began."
---
# Discovery - 0000053-remove-hub

> Created at the start of discovery (P0), before the first coaching question, in every adoption mode.
> Raw findings only. Decisions belong in `design.md`, the Q&A audit trail in `build-log.md`.
> Unreadable signal: say so, and coaching proceeds.

## Header (all modes)

| Field | Value |
|-------|-------|
| Adoption mode detected | `standard-iterative` |
| Detection signal | Source in `src/` beside archives in `plan/_archive/` |
| Git pre-flight | Branch `feat/0000053-remove-hub`, cut by the initiative driver from `initiative/0000041-projects-and-tui`. Step 4 merged as #37. |
| Skills inbox | Empty (`ravintio-zero/skills-inbox/` holds no `SKILL.md`) |
| Track | `full` |

## Mode Findings

### Standard Iterative

- Current version (`docs/about.md`, `product.yml`): `0.16.0`. Step bump is minor.
- Backlog entry: `0000045-remove-hub`. Two conditions apply. After `ccl install` on a Mac with the old hub, launchd finds no `com.ccl.hub-supervisor` job. The data folder then holds no `hub/` folder, no `hub-health.json`, and no supervisor log.
- Hub code: `src/hub/` holds the folder writer, the starter, the supervisor, the health file, and the launch agent. `src/cli/hub.go` is the `ccl hub` command. About 2,900 lines of Go and tests sit in these paths.
- Hub references outside `src/hub/`: `src/install` (installer, `HubBashProbe`, uninstall), `src/cli` (`install.go`, `doctor_checks.go`, `list.go`, `close.go`, `snapshot.go`), `src/sessions` (`CloseAll`), `src/registry` (`Entry.Hub`), and `src/lifecycle` (`IncludeHub`, `Session.Hub`, reopen order, `update.go`).
- Schema changes: the chart lists two destructive rows for step 5. They remove the `hub` component with its data contract and the `hub` field of `sessions.json`. Discovery also found `Session.Hub` in `job.json`, which the chart does not list. It is a third destructive change.
- ADRs on the hub: ADR-0000013 (allowlist), ADR-0000015 (backoff), ADR-0000022 (supervisor stops). `docs/adr/.next-id` reads `0000029`.
- Queue: `plan/.initiative-queue/` holds `resume-uses-repo-names`. The work already exists. `resolveRepo` calls `projectByName` since step 3. `src/resume/docs/scope.md` still describes the old repo catalogue.
- Chart decisions: six rows name step 5 (see the build log).
- Baseline: `go test ./...` on the base commit. `baseline-failures.md` records the result.
- Local state on the human's Mac: the data folder holds `hub/`, `hub-health.json`, and `logs/`. The real launchd job needs a local check.
