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
| End | `2026-12-05T01:46:45Z` |
| Wall clock | `1` |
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

Scope Lock (happy path): The human runs `ccl project add` on a folder nested under the projects folder. The command saves it under the joined path name [source: draft-accepted (initiative)]

Scope Lock (first-run path): With no `root` file, the projects folder is `~/d` [source: draft-accepted (initiative)]

Scope Lock (error path): The add fails if the joined name breaks the name rule. A name that another project holds also fails. The human then passes `--name` [source: draft-accepted (initiative)]

Scope Lock (cross-session continuity): The `root` file persists across runs. An atomic rename writes it, so a stopped write leaves the old value [source: draft-accepted (initiative)]

Scope Lock complete. All four scenario paths captured.

Design confirmed: draft-accepted (initiative) (2026-12-05T01:46:45Z)

Complete: P0 (2026-12-05T01:46:45Z)

### P1: Plan

| Field | Value |
|-------|-------|
| Start | `2026-12-05T01:46:56Z` |
| End | `2026-12-05T01:48:04Z` |
| Wall clock | `1` |
| Model tier | primary |
| Skills loaded | ravintio-plan |
| Agents spawned | `0` |
| MCP calls | `0` |
| Parallel task batches | `0` |
| Notes | Three requirements and ADR-0000036. The consistency check is clean. |

Schema change approved (initiative chart): src/projects/docs/migrations/proposed-root-file.md

Complete: P1 (2026-12-05T01:48:04Z)

### P2: Implement

| Field | Value |
|-------|-------|
| Start | `2026-12-05T01:48:47Z` |
| End | `2026-12-05T01:52:41Z` |
| Wall clock | `3` |
| Model tier | primary |
| Skills loaded | ravintio-implement |
| Agents spawned | `0` |
| MCP calls | `0` |
| Parallel task batches | `0` |
| Notes | One-file units run inline, in turn. |
- In progress: U-root (2026-12-05T01:48:49Z)
- RED: U-root (2026-12-05T01:48:49Z)
  - Detail: REQ-001, REQ-002: `root_test.go` fails to build because `Root`, `SetRoot`, and `DefaultName` do not exist
- GREEN: U-root (2026-12-05T01:49:15Z)
  - Detail: the `projects` tests pass
- Lint: U-root: golangci-lint run, 0 issues (2026-12-05T01:49:15Z)
- Tests run: REQ-001: src/projects/root_test.go (2026-12-05T01:49:15Z)
- Tests run: REQ-002: src/projects/root_test.go (2026-12-05T01:49:15Z)
- Done: U-root (content, inline, none, 2026-12-05T01:49:15Z)
- In progress: U-cmd (2026-12-05T01:49:15Z)
- RED: U-cmd (2026-12-05T01:49:29Z)
  - Detail: REQ-001, REQ-002: `ccl project root` is unknown, and a nested folder gets its last part as its name
- GREEN: U-cmd (2026-12-05T01:49:38Z)
  - Detail: the `cli` tests pass
- Lint: U-cmd: golangci-lint run, 0 issues (2026-12-05T01:49:38Z)
- Tests run: REQ-001: src/cli/project_root_test.go (2026-12-05T01:49:38Z)
- Tests run: REQ-002: src/cli/project_root_test.go (2026-12-05T01:49:38Z)
- Done: U-cmd (content, inline, none, 2026-12-05T01:49:38Z)
- In progress: U-help (2026-12-05T01:49:38Z)
- RED: U-help (2026-12-05T01:49:49Z)
  - Detail: REQ-001, REQ-002: no `project root` page exists, and the `add` page states the old default
- GREEN: U-help (2026-12-05T01:50:05Z)
  - Detail: the `cli` tests pass
- Lint: U-help: golangci-lint run, 0 issues (2026-12-05T01:50:05Z)
- Tests run: REQ-001: src/cli/help_root_test.go (2026-12-05T01:50:05Z)
- Tests run: REQ-002: src/cli/help_root_test.go (2026-12-05T01:50:05Z)
- Done: U-help (content, inline, none, 2026-12-05T01:50:05Z)
- In progress: U-backend (2026-12-05T01:50:05Z)
- RED: U-backend (2026-12-05T01:50:08Z)
  - Detail: REQ-003: `tui_default_test.go` fails to build because `tuiBackend.DefaultName` does not exist
- GREEN: U-backend (2026-12-05T01:50:28Z)
  - Detail: the `cli` tests pass
- Lint: U-backend: golangci-lint run, 0 issues (2026-12-05T01:50:28Z)
- Tests run: REQ-003: src/cli/tui_default_test.go (2026-12-05T01:50:28Z)
- Done: U-backend (content, inline, none, 2026-12-05T01:50:28Z)
- In progress: U-iface (2026-12-05T01:50:28Z)
- RED: U-iface (2026-12-05T01:50:35Z)
  - Detail: REQ-003: `model_test.go` fails to build because `Backend` has no `DefaultName`
- GREEN: U-iface (2026-12-05T01:50:48Z)
  - Detail: every package passes
- Lint: U-iface: golangci-lint run, 0 issues (2026-12-05T01:50:48Z)
- Tests run: REQ-003: src/tui/model_test.go (2026-12-05T01:50:48Z)
- Done: U-iface (content, inline, none, 2026-12-05T01:50:48Z)
- In progress: U-prompt (2026-12-05T01:50:48Z)
- RED: U-prompt (2026-12-05T01:50:54Z)
  - Detail: REQ-003: the name prompt holds the last path part and calls no backend
- GREEN: U-prompt (2026-12-05T01:51:26Z)
  - Detail: every package passes. Two older add tests and the capture states now set the fake default name.
- Lint: U-prompt: golangci-lint run, 0 issues (2026-12-05T01:51:26Z)
- Tests run: REQ-003: src/tui/projects_test.go, src/tui/capture_test.go (2026-12-05T01:51:26Z)
- Done: U-prompt (content, inline, none, 2026-12-05T01:51:26Z)
- In progress: U-docs (2026-12-05T01:51:26Z)
- RED: U-docs (2026-12-05T01:52:14Z)
  - Detail: the unit changes prose only. The living docs lacked the projects folder and the new default name.
- GREEN: U-docs (2026-12-05T01:52:14Z)
  - Detail: the docs hold the new wording and `prose-check` passes
- Lint: U-docs: golangci-lint run, 0 issues (2026-12-05T01:52:15Z)
- Done: U-docs (content, inline, none, 2026-12-05T01:52:15Z)
- Tests run: full suite: 680 passed, 0 failed (2026-12-05T01:52:41Z)
- Timing: ccl --help slowest 0.191 s, limit 0.5 s (2026-12-05T01:52:41Z)

Complete: P2 (2026-12-05T01:52:41Z)

### P3: Validate and Accept

| Field | Value |
|-------|-------|
| Start | `2026-12-05T01:52:53Z` |
| End | `2026-12-05T01:54:39Z` |
| Wall clock | `1` |
| Model tier | primary |
| Skills loaded | ravintio-validate-and-accept |
| Agents spawned | `1` |
| MCP calls | `0` |
| Parallel task batches | `0` |
| Notes | The docs edit pass runs on one subagent. The rest runs inline. |
- Tests run: full suite: clean clone passed, 0 failed, 0 new against the baseline (2026-12-05T01:54:39Z)
- Docs edit pass: 1 cycle, 4 changed lines in docs/component-registry.md, docs/user-guide.md, and the changelog, prose-check exit 0 (2026-12-05T01:54:39Z)
- Dispatch: docs edit pass on one subagent, primary tier (sonnet) (2026-12-05T01:54:39Z)
- Security review: 0 critical, 0 high, 1 low, 1 informational (2026-12-05T01:54:39Z)

Complete: P3 (2026-12-05T01:54:39Z)

### P4: Ship

| Field | Value |
|-------|-------|
| Start | `2026-12-05T01:55:05Z` |
| End | `2026-12-05T01:55:05Z` |
| Wall clock | `1` |
| Model tier | primary |
| Skills loaded | ravintio-ship |
| Agents spawned | `0` |
| MCP calls | `0` |
| Parallel task batches | `0` |
| Notes | Initiative step. The PR comes before the archive, and the merge queue sets the version. |

Complete: P4 (2026-12-05T01:55:05Z)

---

## Summary

| Metric | Value |
|--------|-------|
| Total phases completed | `5` |
| Total wall clock | `9` |
| Total agents spawned | `1` |
| Total MCP calls | `0` |
| Phases using parallelism | `0` |
| Primary tier agent calls | `1` |
| Cheaper tier agent calls | `0` |
| Self-corrections | `0` |
| Phases skipped | `none` |

CI duration: 109s (run 47464402031, 2026-12-05T01:57:42Z)
Queue: read again before the archive. No item names step 1.
Pack gap filed: `~/d/ravintio/zero/plan/backlog/0000755-step-session-strict-ack/entry.md`, uncommitted (2026-12-05T01:57:42Z)
