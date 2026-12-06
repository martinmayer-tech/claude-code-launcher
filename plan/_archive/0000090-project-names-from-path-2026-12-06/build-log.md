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
| Pipeline start | `2026-12-06T02:22:56Z` |
| Tool | `claude-code` |
| Primary model | `claude-sonnet-5-5` |
| Cheaper model | `claude-haiku-5-5` |
| Run speed | `standard` |

---

## Phase Log

### P0: Discovery

| Field | Value |
|-------|-------|
| Start | `2026-12-06T02:22:56Z` |
| End | `2026-12-06T02:23:21Z` |
| Wall clock | `0` |
| Model tier | primary |
| Skills loaded | ravintio-orchestrator |
| Agents spawned | `0` |
| MCP calls | `0` |
| Parallel task batches | `0` |
| Notes | Initiative 0000089 step 1, titled "Project names from the path". |

Run mode: autonomous (2026-12-06T02:22:56Z)

Run speed: standard (2026-12-06T02:22:56Z)

Adoption mode: standard-iterative (signal: source in `src/` beside an archive in `plan/_archive/`)

Track: full

Version: last known 0.26.0, step bump minor (planned 0.27.0). The merge queue sets the released version.

Queue: no item names step 1.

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

Baseline: on base commit 5e516e6 in a clean clone, these gates pass: `go test -race ./...`, the 80% coverage gate (92.1%), `gofumpt`, `golangci-lint`, `govulncheck`, and `scripts/file-gates.sh`. The step skips the pack suite, as the chart row directs.

P0 exchange (backlog): Q: Pull in entry 0000086? / A: The chart row for step 1 names it, so the step pulled it in and deleted its folder [source: draft-accepted (initiative)]

Scope Lock (happy path): adding `~/d/ravintio/zero` saves `ravintio-zero` [source: draft-accepted (initiative)]

Scope Lock (first-run path): with no `root` file, the projects folder is `~/d` [source: draft-accepted (initiative)]

Scope Lock (error path): a joined name that is invalid or taken fails the add and saves nothing, and `--name` fixes it [source: draft-accepted (initiative)]

Scope Lock (cross-session continuity): an atomic write of the `root` file keeps the old value after an interruption [source: draft-accepted (initiative)]

Design confirmation: draft-accepted (initiative) (2026-12-06T02:23:21Z)

Complete: P0 (2026-12-06T02:23:21Z)

### P1: Plan

| Field | Value |
|-------|-------|
| Start | `2026-12-06T02:24:13Z` |
| End | `2026-12-06T02:24:20Z` |
| Wall clock | `0` |
| Model tier | primary |
| Skills loaded | ravintio-plan |
| Agents spawned | `0` |
| MCP calls | `0` |
| Parallel task batches | `0` |
| Notes | Artifacts written inline: three small requirements. |

Schema change approved (initiative chart): src/projects/docs/migrations/proposed-projects-root-setting.md

Complete: P1 (2026-12-06T02:24:20Z)

### P2: Implement

| Field | Value |
|-------|-------|
| Start | `2026-12-06T02:24:59Z` |
| End | `2026-12-06T02:30:35Z` |
| Wall clock | `5` |
| Model tier | primary |
| Skills loaded | ravintio-implement |
| Agents spawned | `4` |
| MCP calls | `0` |
| Parallel task batches | `0` |
| Notes | One-file units run inline. The TUI prompt unit changes two files, so subagents run it. The units run in plan order, split into one-file parts where possible. |

- In progress: u1-store (2026-12-06T02:24:59Z)
- RED: u1-store (2026-12-06T02:24:59Z)
- GREEN: u1-store (2026-12-06T02:25:35Z)
- Lint: u1-store `golangci-lint run` 0 issues (2026-12-06T02:25:35Z)
- Tests run: REQ-001: src/projects (2026-12-06T02:25:35Z)
- Tests run: REQ-002: src/projects (2026-12-06T02:25:35Z)
- Done: u1-store (content, inline, none, 2026-12-06T02:25:35Z)
- In progress: u2a-project-command (2026-12-06T02:25:35Z)
- RED: u2a-project-command (2026-12-06T02:25:40Z)
- GREEN: u2a-project-command (2026-12-06T02:26:01Z)
- Lint: u2a-project-command `golangci-lint run` 0 issues (2026-12-06T02:26:01Z)
- Tests run: REQ-001: src/cli (2026-12-06T02:26:01Z)
- Tests run: REQ-002: src/cli (2026-12-06T02:26:01Z)
- Done: u2a-project-command (content, inline, none, 2026-12-06T02:26:01Z)
- In progress: u2b-help-page (2026-12-06T02:26:01Z)
- RED: u2b-help-page (2026-12-06T02:26:04Z)
- GREEN: u2b-help-page (2026-12-06T02:26:28Z)
- Lint: u2b-help-page `golangci-lint run` 0 issues (2026-12-06T02:26:28Z)
- Tests run: REQ-001: src/cli (2026-12-06T02:26:28Z)
- Done: u2b-help-page (content, inline, none, 2026-12-06T02:26:28Z)
- In progress: u3a-backend-name (2026-12-06T02:26:28Z)
- RED: u3a-backend-name (2026-12-06T02:26:29Z)
- GREEN: u3a-backend-name (2026-12-06T02:26:51Z)
- Lint: u3a-backend-name `golangci-lint run` 0 issues (2026-12-06T02:26:51Z)
- Tests run: REQ-003: src/cli (2026-12-06T02:26:51Z)
- Done: u3a-backend-name (content, inline, none, 2026-12-06T02:26:51Z)
- In progress: u3b-tui-prompt (2026-12-06T02:26:51Z)
- RED: u3b-tui-prompt (2026-12-06T02:27:26Z)
Note: u3b: the implementer reported that the status line hides behind an open prompt. The agent added `promptNote` in `src/tui/view.go`, `model.go`, and `prompt.go`.
- GREEN: u3b-tui-prompt (2026-12-06T02:28:59Z)
- Lint: u3b-tui-prompt `golangci-lint run` 0 issues (2026-12-06T02:28:59Z)
- Tests run: REQ-003: src/tui, src/cli (2026-12-06T02:28:59Z)
Improve: REQ-003: cycle 1: no change worth making (2026-12-06T02:30:02Z)
- Done: u3b-tui-prompt (content, cheaper, low, 2026-12-06T02:30:02Z)
- In progress: u4-living-docs (2026-12-06T02:30:02Z)
- RED: u4-living-docs (2026-12-06T02:30:35Z)
- GREEN: u4-living-docs (2026-12-06T02:30:35Z)
Note: u4 changes no code. Its check ran after the edit: `grep "ccl project root" docs/user-guide.md` matches nothing in the previous commit and 3 lines now.
- Lint: u4-living-docs `prose-check.mjs check` ok, `golangci-lint run` 0 issues (2026-12-06T02:30:35Z)
- Done: u4-living-docs (content, inline, none, 2026-12-06T02:30:35Z)
Tests run: full suite: 688 passed, 0 failed (2026-12-06T02:30:35Z)

Complete: P2 (2026-12-06T02:30:35Z)

### P3: Validate and Accept

| Field | Value |
|-------|-------|
| Start | `2026-12-06T02:30:58Z` |
| End | `2026-12-06T02:32:25Z` |
| Wall clock | `1` |
| Model tier | primary |
| Skills loaded | ravintio-validate-and-accept |
| Agents spawned | `1` |
| MCP calls | `0` |
| Parallel task batches | `0` |
| Notes | One subagent runs the docs edit pass. |
- Docs edit pass: 1 cycle. The subagent (sonnet) reworded one line in the architecture overview, component registry, decisions index, ADR 0000037, and changelog, and two in the user guide. `prose-check` exit 0 (2026-12-06T02:32:25Z)
CI checks: every gate passes in a clean clone. Self-corrections: 0 (2026-12-06T02:32:25Z)

Complete: P3 (2026-12-06T02:32:25Z)

### P4: Ship

| Field | Value |
|-------|-------|
| Start | `2026-12-06T02:32:38Z` |
| End | `2026-12-06T02:32:38Z` |
| Wall clock | `0` |
| Model tier | primary |
| Skills loaded | ravintio-ship |
| Agents spawned | `0` |
| MCP calls | `0` |
| Parallel task batches | `0` |
| Notes | Initiative step: the version bump is skipped, and the archive follows green CI. |

Queue: no item names step 1 at P4.

Complete: P4 (2026-12-06T02:32:38Z)

---

## Summary (filled at ship, P4)

| Metric | Value |
|--------|-------|
| Total phases completed | `5` |
| Total wall clock | `9` |
| Total agents spawned | `5` |
| Total MCP calls | `0` |
| Phases using parallelism | `0` |
| Primary tier agent calls | `2` |
| Cheaper tier agent calls | `3` |
| Self-corrections | `1` |
| Phases skipped | `none` |
Rework: REQ-003: the first GREEN attempt stayed RED because an open prompt hides the status line. The second attempt changed `src/tui/view.go`. The agent logs the marker late, at P4 (2026-12-06T02:37:15Z)
CI duration: 121s (run 47598811773, 2026-12-06T02:37:15Z)
Postmortem: plan/postmortems/2026-12-06-hidden-status-line.md REQ-003 (2026-12-06T02:37:32Z)
Decision applied (initiative chart): A step finds a pack gap, filed as RAVINTIO Zero backlog entry 0000796 (2026-12-06T02:37:32Z)
