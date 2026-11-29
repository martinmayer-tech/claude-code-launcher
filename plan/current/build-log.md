---
title: "Build Log - 0000064-standard-cli-help"
summary: "Working record of the pipeline run, maintained by the orchestrator."
---
# Build Log - 0000064-standard-cli-help

> Created at discovery (P0). Appended by the orchestrator at each phase boundary. Survives session changes.

## Header

| Field | Value |
|-------|-------|
| Feature ID | `0000064-standard-cli-help` |
| Pipeline start | `2026-11-29T16:12:23Z` |
| Tool | `claude-code` |
| Primary model | `claude-sonnet-5-5` |
| Cheaper model | `claude-haiku-5-5` |
| Run speed | `standard` |

---

## Phase Log

### P0: Discovery

| Field | Value |
|-------|-------|
| Start | `2026-11-29T16:12:23Z` |
| End | |
| Wall clock | |
| Model tier | primary |
| Skills loaded | ravintio-orchestrator |
| Agents spawned | `0` |
| MCP calls | `0` |
| Parallel task batches | `0` |
| Notes | Initiative 0000063 step 1. Run mode autonomous (initiative). |

Run mode: autonomous (2026-11-29T16:12:23Z)

Adoption mode: standard-iterative (signal: source in `src/` beside an archive in `plan/_archive/`)

Version: last known 0.18.0, step bump minor (planned 0.19.0). The merge queue sets the released version.

Decision applied (initiative chart): The P0 baseline would run the pack suite, which CI doesn't run

Decision applied (initiative chart): A step breaks a command that someone may use

Decision applied (initiative chart): An inline unit has no `RED:` line

Decision applied (initiative chart): Ship order

Decision applied (initiative chart): Lint

Decision applied (initiative chart): Help layout

Decision applied (initiative chart): A help flag among other arguments

Decision applied (initiative chart): Side effects on each page

Decision applied (initiative chart): A usage error

Decision applied (initiative chart): `ccl project` with no subcommand

Queue: no item names step 1.
