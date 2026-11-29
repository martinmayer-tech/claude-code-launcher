---
title: "Build Log - 0000052-session-tui"
summary: "Working record of the pipeline run, maintained by the orchestrator."
---
# Build Log - 0000052-session-tui

> Created at discovery (P0). Appended by the orchestrator at each phase boundary. Survives session changes.

## Header

| Field | Value |
|-------|-------|
| Feature ID | `0000052-session-tui` |
| Pipeline start | `2026-11-28T13:02:26Z` |
| Tool | `claude-code` |
| Primary model | `claude-sonnet-5-5` |
| Cheaper model | `claude-haiku-5-5` |
| Run speed | `standard` |

---

## Phase Log

### P0: Discovery

| Field | Value |
|-------|-------|
| Start | `2026-11-28T13:02:26Z` |
| End | `2026-11-28T13:06:14Z` |
| Wall clock | `4` |
| Model tier | primary |
| Skills loaded | ravintio-orchestrator |
| Agents spawned | `0` |
| MCP calls | `0` |
| Parallel task batches | `0` |
| Notes | Initiative 0000041 step 4. Run mode autonomous (initiative). |

Run mode: autonomous (2026-11-28T13:03:00Z)

Adoption mode: standard-iterative (signal: source in `src/` beside an archive in `plan/_archive/`)

Version: last known 0.15.0, step bump minor (planned 0.16.0). The merge queue sets the released version.

Decision applied (initiative chart): The P0 baseline would run the pack suite, which CI doesn't run

Decision applied (initiative chart): Two steps conflict on the same file

Decision applied (initiative chart): A step breaks a command that someone may use

Decision applied (initiative chart): Where the TUI code lives

Decision applied (initiative chart): How the TUI starts

Decision applied (initiative chart): The TUI needs live status

Decision applied (initiative chart): Distribution notices

Queue: no items name step 4.

Scope Lock (happy path): The human runs `ccl`, picks a project, opens a session, and sees it running. [source: draft-accepted (initiative)]

Scope Lock (first-run path): With no project or session, both lists show an empty-state line that names `ccl project add`. [source: draft-accepted (initiative)]

Scope Lock (error path): A failed backend call shows in the status line and the program stays open. [source: draft-accepted (initiative)]

Scope Lock (cross-session continuity): The TUI holds no state, so quitting leaves sessions running and a new TUI reads the registry again. [source: draft-accepted (initiative)]

Scope Lock complete. All four scenario paths captured.

Design confirmed: draft-accepted (initiative) (2026-11-28T13:05:00Z)

Deviation: P1 added US-007 (licence file) to the brief and the design, because acceptance criterion 4 had no story. No requirement changed in scope.

Complete: P0 (2026-11-28T13:06:14Z)

### P1: Plan

| Field | Value |
|-------|-------|
| Start | `2026-11-28T13:06:14Z` |
| End | `2026-11-28T13:06:20Z` |
| Wall clock | `1` |
| Model tier | primary |
| Skills loaded | ravintio-plan |
| Agents spawned | `0` |
| MCP calls | `0` |
| Parallel task batches | `0` |
| Notes | The agent wrote the artifacts inline. Autonomous run, so no gate stop. |

Complete: P1 (2026-11-28T13:06:20Z)

### P2: Implement

| Field | Value |
|-------|-------|
| Start | `2026-11-28T13:06:50Z` |
| End | `2026-11-28T13:15:15Z` |
| Wall clock | `9` |
| Model tier | primary |
| Skills loaded | ravintio-implement |
| Agents spawned | `0` |
| MCP calls | `0` |
| Parallel task batches | `0` |
| Notes | The agent ran each unit inline in its own context. The four units run in four sequential batches because each depends on the one before. |

- Done: U-tui (inline, primary, none, 2026-11-28T13:08:08Z)
- Tests run: REQ-001, REQ-002, REQ-003, REQ-004, REQ-006: src/tui/model_test.go (2026-11-28T13:08:08Z)

- Done: U-cli (inline, primary, none, 2026-11-28T13:14:10Z)
- Done: U-licence (inline, primary, none, 2026-11-28T13:14:10Z)
- Tests run: REQ-005, REQ-007: src/cli/tui_test.go, src/cli/licence_test.go (2026-11-28T13:14:10Z)
- Tests run: full suite: all packages pass with the race detector (2026-11-28T13:14:10Z)

Deviation: `src/cli/gates_test.go` held `TestReq004GoModHasNoRequireLine`. ADR-0000028 allows three direct modules, so the test now allows only those direct requires.

Finding: bubbletea v1.3.10 queries the terminal background at start-up, in every ccl command on a terminal. A terminal that doesn't answer delays the start by up to 5 seconds. Terminal.app answers at once. The quirks file records it.

- Done: U-docs (inline, primary, none, 2026-11-28T13:15:15Z)
- Tests run: full suite: all packages pass with the race detector (2026-11-28T13:15:15Z)

Complete: P2 (2026-11-28T13:15:15Z)

### P3: Validate and Accept

| Field | Value |
|-------|-------|
| Start | `2026-11-28T13:15:33Z` |
| End | `2026-11-28T13:17:10Z` |
| Wall clock | `2` |
| Model tier | primary |
| Skills loaded | ravintio-validate-and-accept |
| Agents spawned | `1` |
| MCP calls | `0` |
| Parallel task batches | `0` |
| Notes | The agent ran each check inline. |

- Done: docs edit pass (subagent, primary, none, 2026-11-28T13:17:10Z). Cycles: 1. No change worth making. prose-check exit 0.
- Self-correction: the first frame showed an empty state. The agent added a loading line and a test.

Complete: P3 (2026-11-28T13:17:10Z)

### P4: Ship

| Field | Value |
|-------|-------|
| Start | `2026-11-28T13:17:23Z` |
| End | `2026-11-28T13:17:29Z` |
| Wall clock | `1` |
| Model tier | primary |
| Skills loaded | ravintio-ship |
| Agents spawned | `0` |
| MCP calls | `0` |
| Parallel task batches | `0` |
| Notes | Initiative step. The merge queue sets the version. |

Complete: P4 (2026-11-28T13:17:29Z)

## Summary

| Metric | Value |
|--------|-------|
| Total phases completed | `5` |
| Total wall clock | `16` |
| Total agents spawned | `1` |
| Total MCP calls | `0` |
| Phases using parallelism | `0` |
| Primary tier agent calls | `1` |
| Cheaper tier agent calls | `0` |
| Self-corrections | `1` |
| Phases skipped | none |
CI duration: 68s (run 46148917707, 2026-11-28T13:19:27Z)

- Deviation (found at initiative delivery, 2026-11-28): no inline unit has a `RED:` or `GREEN:` line. Each `Done:` line lists the tier second, as `(inline, primary, ...)`, so `build-log-check.mjs` rule 7 skipped the check. No record shows a failing test before each unit. Delivery records the gap and writes no RED line after the fact.
