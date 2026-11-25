---
title: "Build Log - 0000032-terminal-adapter-real-terminal"
summary: "Working record of the pipeline run, maintained by the orchestrator."
---
# Build Log - 0000032-terminal-adapter-real-terminal

> Created at discovery (P0). Appended by the orchestrator at each phase boundary. Survives session changes.

## Header

| Field | Value |
|-------|-------|
| Feature ID | `0000032-terminal-adapter-real-terminal` |
| Pipeline start | `2026-11-25T07:20:00Z` |
| Tool | `claude-code` |
| Primary model | `claude-sonnet-5-5` |
| Cheaper model | `claude-haiku-5-5` |
| Run speed | `standard` |

---

## Phase Log

### P0: Discovery

| Field | Value |
|-------|-------|
| Start | `2026-11-25T07:20:00Z` |
| End | `2026-11-25T07:22:11Z` |
| Wall clock | `3` |
| Model tier | primary |
| Skills loaded | ravintio-orchestrator |
| Agents spawned | `0` |
| MCP calls | `0` |
| Parallel task batches | `0` |
| Notes | initiative 0000031 step 1 |

- Run mode: autonomous (2026-11-25T07:20:00Z)
- Adoption mode: standard-iterative (signal: source in src/ beside plan/_archive/)
- Backlog entry 0000033 pulled in from the step row. The brief commit deletes its folder.
- Queue: no items name step 1.
- Decision applied (initiative chart): The real-Terminal suite needs `CCL_E2E=1` and opens real windows
- Decision applied (initiative chart): The step session lacks the Terminal Automation grant, and `osascript` returns error -1743
- Decision applied (initiative chart): A window closes while `list.applescript` reads it
- Decision applied (initiative chart): A bulk read can't return the custom title of every window
- Decision applied (initiative chart): The fix changes the terminal contract that `sessions`, `resume`, `lifecycle`, or `install` call
- Decision applied (initiative chart): `doctor` can't tell a denied grant from a timeout
- Version: last known 0.12.0, step bump patch, planned 0.12.1
- Complete: P0 (2026-11-25T07:22:11Z)

---

- Scope Lock (happy path): ccl open parses id and tty from real Terminal and doctor reports ok [source: draft-accepted (initiative)]
- Scope Lock (first-run path): the first call may prompt for the Automation grant and maps to ErrPermission [source: draft-accepted (initiative)]
- Scope Lock (error path): each failure gets its own fix text and the launcher stays on disk [source: draft-accepted (initiative)]
- Scope Lock (cross-session continuity): Close removes a left launcher through the title uuid [source: draft-accepted (initiative)]
- Scope Lock complete. All four scenario paths captured.

### P1: Plan

| Field | Value |
|-------|-------|
| Start | `2026-11-25T07:22:11Z` |
| End | `2026-11-25T07:22:11Z` |
| Wall clock | `1` |
| Model tier | primary |
| Skills loaded | ravintio-plan |
| Agents spawned | `0` |
| MCP calls | `0` |
| Parallel task batches | `0` |
| Notes | autonomous, no gate |

- Complete: P1 (2026-11-25T07:22:11Z)

### P2: Implement

| Field | Value |
|-------|-------|
| Start | `2026-11-25T07:22:26Z` |
| End | `2026-11-25T07:42:10Z` |
| Wall clock | `19` |
| Model tier | primary |
| Skills loaded | ravintio-implement |
| Agents spawned | `0` |
| MCP calls | `0` |
| Parallel task batches | `0` |
| Notes | Each unit is a small edit. The agent ran the TDD loop inline instead of dispatching subagents. |

- Departure: units U1 to U3 run inline in batch order, not as parallel subagents. Each unit touches one or two files.
- Deviation: the real-Terminal run found that a window with a running program ignores `close`. The agent added REQ-006, ADR 0000020, and a hangup in `close.applescript`. Design, scope, execution plan, and story map now list it.
- Decision applied (initiative chart): the session holds the Automation grant, so the agent ran the real-Terminal suite with `CCL_E2E=1`. It passed with no window left open. The human repeat run stays after the step.
- Tests run: REQ-001: src/terminal/osascript_test.go (2026-11-25T07:38:20Z)
- Tests run: REQ-002: src/terminal/osascript_test.go (2026-11-25T07:38:20Z)
- Tests run: REQ-003: src/terminal/osascript_test.go (2026-11-25T07:38:20Z)
- Tests run: REQ-004: src/install/probe_test.go (2026-11-25T07:38:20Z)
- Tests run: REQ-006: src/terminal/osascript_test.go (2026-11-25T07:38:20Z)
- Tests run: full suite: 10 passed, 0 failed (2026-11-25T07:38:20Z)
- Complete: P2 (2026-11-25T07:38:20Z)

### P3: Validate and Accept

| Field | Value |
|-------|-------|
| Start | `2026-11-25T07:42:10Z` |
| End | `2026-11-25T07:42:10Z` |
| Wall clock | `0` |
| Model tier | primary |
| Skills loaded | ravintio-validate-and-accept |
| Agents spawned | `0` |
| MCP calls | `0` |
| Parallel task batches | `0` |
| Notes | autonomous, no gate. The agent logged this block after the checks ran, so Start is the logging time. The checks began about 07:38. |

- Skipped: docs edit subagent (prose-check exited 0 on every changed doc)
- Complete: P3 (2026-11-25T07:42:10Z)

### P4: Ship

| Field | Value |
|-------|-------|
| Start | `2026-11-25T07:42:24Z` |
| End | `2026-11-25T07:42:24Z` |
| Wall clock | `1` |
| Model tier | primary |
| Skills loaded | ravintio-ship |
| Agents spawned | `0` |
| MCP calls | `0` |
| Parallel task batches | `0` |
| Notes | initiative step: the PR comes first, then archive after CI |

- Complete: P4 (2026-11-25T07:42:24Z)

---

## Summary (filled at ship, P4)

| Metric | Value |
|--------|-------|
| Total phases completed | `5` |
| Total wall clock | `22` |
| Total agents spawned | `0` |
| Total MCP calls | `0` |
| Phases using parallelism | `0` |
| Primary tier agent calls | `0` |
| Cheaper tier agent calls | `0` |
| Self-corrections | `0` |
| Phases skipped | none |
- CI duration: 34s (run 45570350635, 2026-11-25T07:44:13Z)
