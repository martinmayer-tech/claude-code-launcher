---
title: "Build Log - 0000101-fix-the-stale-chart-link"
summary: "Working record of the pipeline run, maintained by the orchestrator."
---
# Build Log - 0000101-fix-the-stale-chart-link

> Created at discovery (P0). Appended by the orchestrator at each phase boundary. Survives session changes.

## Header

| Field | Value |
|-------|-------|
| Feature ID | `0000101-fix-the-stale-chart-link` |
| Pipeline start | `2026-12-07T13:21:27Z` |
| Tool | `claude-code` |
| Primary model | `claude-sonnet-5-5` |
| Cheaper model | `claude-haiku-5-5` |
| Run speed | `standard` |

Run mode: autonomous (2026-12-07T13:21:27Z, initiative step)

---

## Phase Log

### P0: Discovery

| Field | Value |
|-------|-------|
| Start | `2026-12-07T13:21:27Z` |
| End | |
| Wall clock | |
| Model tier | primary |
| Skills loaded | ravintio-orchestrator |
| Agents spawned | 0 |
| MCP calls | 0 |
| Parallel task batches | 0 |
| Notes | Initiative 0000096 step 3. Light track. |

- Adoption mode: standard-iterative (archive beside `src/`)
- Track: light (chart accepts it)
- Decisions: `decision-rows.mjs list --step 3` lists 7 rows.
- Decision applied (initiative chart): The P0 baseline would run the pack suite, which CI doesn't run
- Decision applied (initiative chart): An inline unit has no `RED:` line
- Decision applied (initiative chart): Ship order
- Decision applied (initiative chart): Lint
- Decision applied (initiative chart): A `Blocked:` line
- Decision applied (initiative chart): A step finds a pack gap
- Decision applied (initiative chart): The link target
- Version: last known 0.27.1, step bump patch, planned 0.27.2. The merge queue writes the released version.
- Queue: no item names step 3.

---

<!-- Skipped phase. A phase with no block needs a line "Skipped: P<n> ({reason})". -->

Skipped: P1 (chart row: step 3, The step changes one docs link, with the exact target in `## Decisions`)

---

## Summary (filled at ship, P4)

| Metric | Value |
|--------|-------|
| Total phases completed | |
| Total wall clock | |
| Total agents spawned | |
| Total MCP calls | |
| Phases using parallelism | |
| Primary tier agent calls | |
| Cheaper tier agent calls | |
| Self-corrections | |
| Phases skipped | |
