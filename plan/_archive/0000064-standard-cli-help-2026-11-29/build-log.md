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
| End | `2026-11-29T16:13:35Z` |
| Wall clock | `1` |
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

Scope Lock (happy path): The human runs `ccl project add --help`, reads the usage line, the flags, an example, and the new Terminal window. The command adds no project and opens no window. [source: draft-accepted (initiative)]

Scope Lock (first-run path): With no project or session, every help page prints the same text, because help reads no state. [source: draft-accepted (initiative)]

Scope Lock (error path): An unknown command, an unknown help topic, or a wrong flag prints one message and `Run 'ccl {command} --help'` to stderr and exits 2. [source: draft-accepted (initiative)]

Scope Lock (cross-session continuity): Help writes nothing, so an interrupted run leaves no state. [source: draft-accepted (initiative)]

Scope Lock complete. All four scenario paths captured.

Design confirmed: draft-accepted (initiative) (2026-11-29T16:13:35Z)

Complete: P0 (2026-11-29T16:13:35Z)

### P1: Plan

| Field | Value |
|-------|-------|
| Start | `2026-11-29T16:13:48Z` |
| End | `2026-11-29T16:14:56Z` |
| Wall clock | `1` |
| Model tier | primary |
| Skills loaded | ravintio-plan |
| Agents spawned | `0` |
| MCP calls | `0` |
| Parallel task batches | `0` |
| Notes | The agent writes the artifacts inline. Autonomous run, so no gate stop. |

Complete: P1 (2026-11-29T16:14:56Z)

### P2: Implement

| Field | Value |
|-------|-------|
| Start | `2026-11-29T16:14:56Z` |
| End | `2026-11-29T16:17:33Z` |
| Wall clock | `3` |
| Model tier | primary |
| Skills loaded | ravintio-implement |
| Agents spawned | `0` |
| MCP calls | `0` |
| Parallel task batches | `0` |
| Notes | The agent runs each unit inline in its own context. |

- In progress: U-cli (2026-11-29T16:15:38Z)
- RED: U-cli (failing build: help_test.go uses helpPages, which does not exist) (2026-11-29T16:15:43Z)
- GREEN: U-cli (2026-11-29T16:16:56Z)
- Tests run: REQ-001, REQ-002, REQ-003, REQ-004: src/cli/help_test.go (2026-11-29T16:16:56Z)
- Tests run: full suite: all packages pass with the race detector, coverage 91.3% (2026-11-29T16:16:56Z)
- Done: U-cli (inline, primary, none, 2026-11-29T16:17:24Z)
- Done: U-docs (inline, primary, none, 2026-11-29T16:17:24Z)

Deviation: The design said each Command carries a Help page. The code keeps the pages in a table, helpPages in src/cli/help.go, keyed by command name. The design, ADR-0000033, and the interface contract now say so.

Deviation: The tests and code landed in one unit. RED is a failing build because help_test.go used helpPages before it existed.

Deviation: TestReq002AddUsageErrors in project_test.go listed bare ccl project as a usage error. The chart decision makes it print the page with exit 0, so the case is gone.

Complete: P2 (2026-11-29T16:17:33Z)

### P3: Validate and Accept

| Field | Value |
|-------|-------|
| Start | `2026-11-29T16:17:33Z` |
| End | `2026-11-29T16:18:08Z` |
| Wall clock | `1` |
| Model tier | primary |
| Skills loaded | ravintio-validate-and-accept |
| Agents spawned | `0` |
| MCP calls | `0` |
| Parallel task batches | `0` |
| Notes | Autonomous run, so the evidence goes to the PR. |

Tests run: full suite: all packages pass with the race detector, clean clone passes (2026-11-29T16:18:08Z)

Skipped: docs edit subagent (the prose check passed on every changed doc, 0 cycles)

Complete: P3 (2026-11-29T16:18:08Z)

### P4: Ship

| Field | Value |
|-------|-------|
| Start | `2026-11-29T16:18:22Z` |
| End | `2026-11-29T16:18:30Z` |
| Wall clock | `1` |
| Model tier | primary |
| Skills loaded | ravintio-ship |
| Agents spawned | `0` |
| MCP calls | `0` |
| Parallel task batches | `0` |
| Notes | Initiative step. The merge queue sets the version and merges the PR. |

Complete: P4 (2026-11-29T16:18:30Z)

---

## Summary (filled at ship, P4)

| Metric | Value |
|--------|-------|
| Total phases completed | `5` |
| Total wall clock | `7` |
| Total agents spawned | `0` |
| Total MCP calls | `0` |
| Phases using parallelism | `0` |
| Primary tier agent calls | `0` |
| Cheaper tier agent calls | `0` |
| Self-corrections | `0` |
| Phases skipped | none |
