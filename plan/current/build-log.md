---
title: "Build Log - 0000090-project-names-from-path"
summary: "Working record of the pipeline run, maintained by the orchestrator."
---
# Build Log - 0000090-project-names-from-path

> Created at discovery (P0). Appended by the orchestrator at each phase boundary. Survives session changes.

## Header

| Field | Value |
|-------|-------|
| Feature ID | `0000090-project-names-from-path` |
| Pipeline start | `2026-12-05T01:45:55Z` |
| Tool | `claude-code` |
| Primary model | `claude-sonnet-5-5` |
| Cheaper model | `claude-haiku-5-5` |
| Run speed | `standard` |

---

## Phase Log

### P0: Discovery

| Field | Value |
|-------|-------|
| Start | `2026-12-05T01:45:55Z` |
| End | `pending` |
| Wall clock | `pending` |
| Model tier | primary |
| Skills loaded | ravintio-orchestrator |
| Agents spawned | `0` |
| MCP calls | `0` |
| Parallel task batches | `0` |
| Notes | Initiative 0000089 step 1, titled "Project names from the path". Run mode autonomous (initiative). |

Run mode: autonomous (2026-12-05T01:45:55Z)

Run speed: standard (2026-12-05T01:45:55Z)

Adoption mode: standard-iterative (signal: source in `src/` beside an archive in `plan/_archive/`)

Version: last known 0.25.0, step bump minor (planned 0.26.0). The merge queue sets the released version.

Queue: no item names step 1.

Migration pending: none applies. Resume detection lists no pending migration.

Track: full

Decision applied (initiative chart): The P0 baseline would run the pack suite, which CI doesn't run

Decision applied (initiative chart): An inline unit has no `RED:` line

Decision applied (initiative chart): Ship order

Decision applied (initiative chart): Lint

Decision applied (initiative chart): A `Blocked:` line

Decision applied (initiative chart): A step finds a pack gap

Decision applied (initiative chart): The projects folder setting

Decision applied (initiative chart): The default name

Decision applied (initiative chart): Existing projects

Decision applied (initiative chart): The TUI add prompt

P0 exchange (backlog): Q: Pull in entry 0000086? / A: The chart row for step 1 names it, so the step pulled it in and deleted its folder [source: draft-accepted (initiative)]
