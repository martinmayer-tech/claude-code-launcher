---
title: "Build Log - 0000077-project-add-config-only"
summary: "Working record of the pipeline run, maintained by the orchestrator."
---
# Build Log - 0000077-project-add-config-only

> Created at discovery (P0). Appended by the orchestrator at each phase boundary. Survives session changes.

## Header

| Field | Value |
|-------|-------|
| Feature ID | `0000077-project-add-config-only` |
| Pipeline start | `2026-11-30T07:31:49Z` |
| Tool | `claude-code` |
| Primary model | `claude-sonnet-5-5` |
| Cheaper model | `claude-haiku-5-5` |
| Run speed | `standard` |

---

## Phase Log

### P0: Discovery

| Field | Value |
|-------|-------|
| Start | `2026-11-30T07:31:49Z` |
| End | `2026-11-30T07:33:16Z` |
| Wall clock | `2` |
| Model tier | primary |
| Skills loaded | ravintio-orchestrator |
| Agents spawned | `0` |
| MCP calls | `0` |
| Parallel task batches | `0` |
| Notes | Initiative 0000076 step 1. Run mode autonomous (initiative). |

Run mode: autonomous (2026-11-30T07:31:49Z)

Run speed: standard (2026-11-30T07:31:49Z)

Adoption mode: standard-iterative (signal: source in `src/` beside an archive in `plan/_archive/`)

Version: last known 0.21.0, step bump minor (planned 0.22.0). The merge queue sets the released version.

Queue: no item names step 1.

Migration pending: none applies. Files 0004 to 0009 sit outside `_done/`, and the ledger in `plan/state/migrations.md` lists each as done.

Track: full

Baseline: `go test ./...` on the base commit passed in every package. The chart skips the pack suite.

Decision applied (initiative chart): The P0 baseline would run the pack suite, which CI doesn't run

Decision applied (initiative chart): A step breaks a command that someone may use

Decision applied (initiative chart): An inline unit has no `RED:` line

Decision applied (initiative chart): Ship order

Decision applied (initiative chart): Lint

Decision applied (initiative chart): A `Blocked:` line

Decision applied (initiative chart): The `project add` success line

Decision applied (initiative chart): Help and contract


P0 exchange (backlog): Q: Pull in entry 0000072? / A: The chart row for step 1 names it, so the step pulled it in and deleted its folder [source: draft-accepted (initiative)]

Scope Lock (happy path): `project add` saves the project, prints the next-command hint, and opens no window [source: draft-accepted (initiative)]

Scope Lock (first-run path): The store creates its folder on the first write, as before, and no window opens [source: draft-accepted (initiative)]

Scope Lock (error path): A trust, name, or store failure exits as before and saves nothing. The open-failure message no longer applies [source: draft-accepted (initiative)]

Scope Lock (cross-session continuity): The save is the only write, so an interruption leaves no project or a whole one [source: draft-accepted (initiative)]

Scope Lock complete. All four scenario paths captured.

Complete: P0 (2026-11-30T07:33:16Z)

### P1: Plan

| Field | Value |
|-------|-------|
| Start | `2026-11-30T07:33:42Z` |
| End | `2026-11-30T07:34:33Z` |
| Wall clock | `1` |
| Model tier | primary |
| Skills loaded | ravintio-plan |
| Agents spawned | `0` |
| MCP calls | `0` |
| Parallel task batches | `0` |
| Notes | The plan holds one requirement set. No ADR applies. |

Complete: P1 (2026-11-30T07:34:33Z)

### P2: Implement

| Field | Value |
|-------|-------|
| Start | `2026-11-30T07:34:42Z` |
| End | `2026-11-30T07:36:30Z` |
| Wall clock | `2` |
| Model tier | primary |
| Skills loaded | ravintio-implement |
| Agents spawned | `0` |
| MCP calls | `0` |
| Parallel task batches | `0` |
| Notes | Both units run inline. Batch 2 waits for batch 1, so nothing runs in parallel. |

- In progress: U-code (2026-11-30T07:35:08Z)
- RED: U-code (2026-11-30T07:35:08Z)
  - Detail: REQ-001 and REQ-002: TestReq001AddOpensNoWindow, TestReq002AddPrintsTheNextCommand, TestReq001AddJSONHoldsNameAndPathOnly, TestReq001ProjectAddPageSaysItOpensNoWindow fail on the old code
- GREEN: U-code (2026-11-30T07:35:42Z)
- Lint: U-code: golangci-lint run, 0 issues (2026-11-30T07:35:42Z)
- Tests run: REQ-001, REQ-002: src/cli/project_test.go, src/cli/help_test.go (2026-11-30T07:35:42Z)
- Done: U-code (content, inline, none, 2026-11-30T07:35:42Z)
- In progress: U-docs (2026-11-30T07:36:08Z)
- RED: U-docs (2026-11-30T07:36:08Z)
  - Detail: the existing test `TestReq001ProjectAddPageSaysItOpensNoWindow` covers the help text. The docs unit changes prose only, so the grep for old wording is its red check
- GREEN: U-docs (2026-11-30T07:36:24Z)
  - Detail: the grep finds no old wording, `prose-check` passes, and the CI gates pass
- Lint: U-docs: golangci-lint run, 0 issues (2026-11-30T07:36:24Z)
- Tests run: full suite: all packages passed, 0 failed, coverage 91.3% (2026-11-30T07:36:24Z)
- Done: U-docs (content, inline, none, 2026-11-30T07:36:24Z)

Complete: P2 (2026-11-30T07:36:30Z)

### P3: Validate and Accept

| Field | Value |
|-------|-------|
| Start | `2026-11-30T07:36:39Z` |
| End | `2026-11-30T07:37:18Z` |
| Wall clock | `1` |
| Model tier | primary |
| Skills loaded | ravintio-validate-and-accept |
| Agents spawned | `1` |
| MCP calls | `0` |
| Parallel task batches | `1` |
| Notes | Docs edit pass runs on a subagent. The rest runs inline. |

Tests run: full suite: clean clone passed, 0 failed, 0 new against the baseline (2026-11-30T07:37:18Z)

Docs edit pass: 1 cycle, 1 edit in the changelog, prose-check exit 0 (2026-11-30T07:37:18Z)

Self-corrections: 0

Complete: P3 (2026-11-30T07:37:18Z)

### P4: Ship

| Field | Value |
|-------|-------|
| Start | `2026-11-30T07:37:28Z` |
| End | `2026-11-30T07:42:18Z` |
| Wall clock | `5` |
| Model tier | primary |
| Skills loaded | ravintio-ship |
| Agents spawned | `0` |
| MCP calls | `0` |
| Parallel task batches | `0` |
| Notes | Initiative step. The PR comes before the archive, and the merge queue sets the version. |

CI duration: 55s (run 46375601268, 2026-11-30T07:42:18Z)

Complete: P4 (2026-11-30T07:42:18Z)

---

## Summary

| Metric | Value |
|--------|-------|
| Total phases completed | `5` |
| Total wall clock | `11` |
| Total agents spawned | `1` |
| Total MCP calls | `0` |
| Phases using parallelism | `1` |
| Primary tier agent calls | `1` |
| Cheaper tier agent calls | `0` |
| Self-corrections | `0` |
| Phases skipped | `none` |
