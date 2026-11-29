---
title: "Discovery - 0000064-standard-cli-help"
summary: "Raw discovery-pass findings: what the orchestrator knew before coaching began."
---
# Discovery - 0000064-standard-cli-help

> Created at the start of discovery (P0), before the first coaching question, in every adoption mode.
> Raw findings only. Decisions belong in `design.md`, the Q&A audit trail in `build-log.md`.
> Unreadable signal: say so, and coaching proceeds.

## Header (all modes)

| Field | Value |
|-------|-------|
| Adoption mode detected | `standard-iterative` |
| Detection signal | Source in `src/` beside archives in `plan/_archive/` |
| Git pre-flight | Branch `feat/0000064-standard-cli-help`, cut by the initiative driver from `initiative/0000063-cli-help-and-tui-v2`. Step 1 of 3. |
| Skills inbox | Empty (`ravintio-zero/skills-inbox/` holds no `SKILL.md`) |
| Track | `full` |

## Mode Findings

### Standard Iterative

- Current version (`docs/about.md`, `product.yml`): `0.18.0`. Step bump is minor.
- Prior features (`plan/_archive/`): 0000049 to 0000055, including 0000052 session TUI and 0000055 animated characters.
- Constraining ADRs: ADR-0000001 (Go standard library only) as amended by ADR-0000028 for the Charm modules. ADR-0000027 fixes the TUI `Backend` interface.
- Component map: `cli` owns the command registry in `src/cli/cli.go` and one file for each command. The step changes `cli` only. No component owns help text apart from `cli`.
- Backlog entry: `0000062-standard-cli-help`. Its acceptance asks for a table test over every registered command and a test that the `project add` page names the new Terminal window.
- Registered commands: `close`, `doctor`, `install`, `list`, `motion`, `open`, `project`, `restart`, `restore`, `resume`, `snapshot`, `tui`, `uninstall`, `update`. Hidden: `probe`, `job-run`.
- Current behaviour: `Run` strips `--json`, then prints the command list for `ccl`, `--help`, `-h`, and `help`. A command receives its own arguments and rejects `--help` as an unknown flag or a usage error. `project` takes a subcommand (`add`, `list`, `remove`, `set`).
- Usage errors: each command builds `usage: ...` text with `UsageErrorf`. `finish` prints `ccl: {message}` and exits 2.
- Queue: `plan/.initiative-queue/` holds no item for step 1.
- Chart decisions: ten rows name step 1 (see the build log).
- Tools: `golangci-lint` exists on the path. `freeze` does not exist there, and step 1 needs no image.
- Baseline: `go test ./...` runs in the background. The result goes to `plan/current/baseline-failures.md`.
