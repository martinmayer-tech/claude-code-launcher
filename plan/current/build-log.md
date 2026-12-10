---
title: "Build Log - 0000123-coverage-gate-refuses-a-terminal"
summary: "Working record of the pipeline run, maintained by the orchestrator."
---
# Build Log - 0000123-coverage-gate-refuses-a-terminal

> Created at discovery (P0). Appended by the orchestrator at each phase boundary. Survives session changes.

## Header

| Field | Value |
|-------|-------|
| Feature ID | `0000123-coverage-gate-refuses-a-terminal` |
| Pipeline start | `2026-12-10T12:59:14Z` |
| Tool | `claude-code` |
| Primary model | `claude-sonnet-5-5` |
| Cheaper model | `claude-haiku-5-5` |
| Run speed | `standard` |

---

## Phase Log

### P0: Discovery

| Field | Value |
|-------|-------|
| Start | `2026-12-10T12:59:14Z` |
| End | `` |
| Wall clock | `` |
| Model tier | primary |
| Skills loaded | ravintio-orchestrator |
| Agents spawned | `0` |
| MCP calls | `0` |
| Parallel task batches | `0` |
| Notes | initiative step 5 of 0000114 |

- Run mode: autonomous (2026-12-10T12:59:14Z).
- Run speed: standard (2026-12-10T12:59:14Z).
- Adoption mode: standard-iterative (signal: source in src/ beside plan/_archive).
- Decision applied (initiative chart): The P0 baseline would run the pack suite, which CI doesn't run.
- Decision applied (initiative chart): An inline unit has no `RED:` line.
- Decision applied (initiative chart): Ship order.
- Decision applied (initiative chart): Lint.
- Decision applied (initiative chart): A `Blocked:` line.
- Decision applied (initiative chart): The form of a `Resolved:` line.
- Decision applied (initiative chart): `git rm -r plan/current` refuses on staged changes at archive time.
- Decision applied (initiative chart): A step finds a pack gap.
- Decision applied (initiative chart): The coverage gate waits on a terminal.
- Decision applied (initiative chart): A key the step adds.
- Decision not applicable (initiative chart): The TUI needs a process run, such as `git`: the step changes no TUI code.
- Decision applied (initiative chart): How the script detects a terminal.
