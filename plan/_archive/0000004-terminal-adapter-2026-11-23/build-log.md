---
title: "Build Log - 0000004-terminal-adapter"
summary: "Working record of the pipeline run, maintained by the orchestrator."
---
# Build Log - 0000004-terminal-adapter

> Created at discovery (P0). Appended by the orchestrator at each phase boundary. Survives session changes.

## Header

| Field | Value |
|-------|-------|
| Feature ID | `0000004-terminal-adapter` |
| Pipeline start | `2026-11-23T01:34:56Z` |
| Tool | `claude-code` |
| Primary model | `claude-sonnet-5-5` |
| Cheaper model | `claude-haiku-5-5` |
| Run speed | `standard` |

---

## Phase Log

### P0: Discovery

| Field | Value |
|-------|-------|
| Start | `2026-11-23T01:34:56Z` |
| End | `2026-11-23T01:36:52Z` |
| Wall clock | `1` |
| Model tier | primary |
| Skills loaded | ravintio-orchestrator |
| Agents spawned | 0 |
| MCP calls | 0 |
| Parallel task batches | 0 |
| Notes | initiative 0000001 step 2 |

- Run mode: autonomous (2026-11-23T01:34:56Z, initiative step)
- Decision applied (initiative chart): Two steps conflict on the same file
- Decision applied (initiative chart): A real-window test needs a Terminal Automation grant
- Queue: no items name step 2
- Adoption mode: standard-iterative (signal: source under src/cli/ and one archived run)
- Dependencies: none for step 2 (initiative chart)
- Version: baseline 0.1.0, so the charted minor bump releases 0.2.0 at merge. The merge queue writes the released version.
- Scope Lock (happy path): the caller opens a window, gets the window id and tty, and closes it by id [source: draft-accepted (initiative)]
- Scope Lock (first-run path): the launcher folder does not exist, so the adapter creates it with mode 0700 [source: draft-accepted (initiative)]
- Scope Lock (error path): hostile names, timeouts, error -1743, and a missing window each return a distinct error [source: draft-accepted (initiative)]
- Scope Lock (cross-session continuity): the adapter keeps no state, and an interrupted open leaves at most one launcher file [source: draft-accepted (initiative)]
- Scope Lock complete. All four scenario paths captured.
- Baseline: the clean-clone pack suite started in the background at P0. Its result lands in baseline-failures.md.

Complete: P0 (2026-11-23T01:36:52Z)

---

### P1: Plan

| Field | Value |
|-------|-------|
| Start | `2026-11-23T01:36:52Z` |
| End | `2026-11-23T01:38:44Z` |
| Wall clock | `1` |
| Model tier | primary |
| Skills loaded | ravintio-plan |
| Agents spawned | 0 |
| MCP calls | 0 |
| Parallel task batches | 0 |
| Notes | none |

- ADR ids 0000003 and 0000004 reserved from docs/adr/.next-id
- Plan artifacts: 5 requirements, scope, risks, glossary, story map, execution plan, 2 ADRs, terminal manifest
- Deviation: the agent added ./product.yml to Component Paths in design.md so gate-write allows the terminal entry in product.yml. Scope stays the same.
- consistency-check: clean. human-settings-check: none.

Complete: P1 (2026-11-23T01:38:44Z)

---

### P2: Implement

| Field | Value |
|-------|-------|
| Start | `2026-11-23T01:38:44Z` |
| End | `2026-11-23T01:43:16Z` |
| Wall clock | `4` |
| Model tier | primary |
| Skills loaded | ravintio-implement |
| Agents spawned | 0 |
| MCP calls | 0 |
| Parallel task batches | 0 |
| Notes | none |
- In progress: U1 REQ-001 REQ-002 test-writer (2026-11-23T01:39:49Z)
- RED: U1 REQ-001 REQ-002 (2026-11-23T01:40:41Z)
- GREEN: U1 REQ-001 REQ-002 (2026-11-23T01:40:41Z)
- Done: U1 REQ-001 REQ-002 (code, primary, none, 2026-11-23T01:40:41Z)
- Tests run: REQ-001: src/terminal/terminal_test.go (2026-11-23T01:40:41Z)
- Tests run: REQ-002: src/terminal/launcher_test.go (2026-11-23T01:40:41Z)
- In progress: U2 REQ-003 REQ-004 test-writer (2026-11-23T01:41:08Z)
- RED: U2 REQ-003 REQ-004 (2026-11-23T01:41:36Z)
- GREEN: U2 REQ-003 REQ-004 (2026-11-23T01:41:36Z)
- Done: U2 REQ-003 REQ-004 (code, primary, none, 2026-11-23T01:41:36Z)
- Tests run: REQ-003: src/terminal/osascript_test.go (2026-11-23T01:41:36Z)
- Tests run: REQ-004: src/terminal/osascript_test.go (2026-11-23T01:41:36Z)
- In progress: U3 REQ-005 test-writer (2026-11-23T01:41:50Z)
- RED: U3 REQ-005 (2026-11-23T01:42:15Z)
- GREEN: U3 REQ-005 (2026-11-23T01:42:15Z)
- Done: U3 REQ-005 (code, primary, none, 2026-11-23T01:42:15Z)
- Tests run: REQ-005: src/terminal/contract_test.go, src/terminal/emulator_test.go (2026-11-23T01:42:15Z)
- Done: U4 docs and manifest (content, primary, none, 2026-11-23T01:43:16Z)
- Tests run: full suite: go test -race ./... passes at 93.8% statement coverage. gofumpt, golangci-lint, govulncheck, the coverage gate, and the file gates pass locally (2026-11-23T01:43:16Z)
- Deviation: step 3 merged into the initiative branch while this step ran. The agent merged the initiative branch into this branch and kept both sides of the living docs. It renumbered this step's ADRs from 0000003 and 0000004 to 0000005 and 0000006. The version baseline moved from 0.1.0 to 0.2.0, so the manifest and the plan files now name 0.3.0. The merge queue still sets the released version.
- Deviation: the agent ran the TDD loop in its own session and dispatched no subagent. The units are small, and a dispatch costs more than it saves.
- Deviation: REQ-005 AC-3 and the contract text now name a hostile working folder and an emulated Terminal runner. The contract suite runs the adapter with the emulator in every run, so CI exercises the adapter path. The requirement file matches.
- Deviation: the real-Terminal contract run stays human-verified. The unattended step never ran it (chart decision).
- Parallel batches: 0. U1 to U4 depend on each other.

Complete: P2 (2026-11-23T01:43:16Z)

---

### P3: Validate and Accept

| Field | Value |
|-------|-------|
| Start | `2026-11-23T01:43:16Z` |
| End | `2026-11-23T01:46:31Z` |
| Wall clock | `3` |
| Model tier | primary |
| Skills loaded | ravintio-validate-and-accept |
| Agents spawned | 0 |
| MCP calls | 0 |
| Parallel task batches | 0 |
| Notes | none |
- Checks: gofumpt, golangci-lint, govulncheck, go test -race (93.8% total coverage), the coverage gate, and the file gates pass. Self-correction cycles: 0.
- Clean clone: go test -race ./... passes in a clean clone of HEAD. OS gap: local macos, CI ubuntu.
- Baseline: the full pack suite has 425 suites and ran more than 10 minutes with no end in sight, so the agent stopped waiting. It ran a subset of 12 suites on the base commit and on HEAD. Both give the same result, and the base commit already fails 7 suites. The same gap is in the step 1 retrospective.
- Deviation: the agent dispatched no docs-edit subagent. prose-check.mjs check exited 0 on the first run, so the pass needed no cycle.
- Execution verification: 16 verified, 2 not-verifiable (real Terminal contract run, first CI run).
- Security: 5 findings, none critical or high.

Complete: P3 (2026-11-23T01:46:31Z)

---

### P4: Ship

| Field | Value |
|-------|-------|
| Start | `2026-11-23T01:46:31Z` |
| End | `2026-11-23T01:49:36Z` |
| Wall clock | `3` |
| Model tier | primary |
| Skills loaded | ravintio-ship |
| Agents spawned | 0 |
| MCP calls | 0 |
| Parallel task batches | 0 |
| Notes | none |
- Changelog written. The merge queue sets the version at merge.
- Pull request: #4. CI passed on the PR push. The closing push failed once when govulncheck lost its network connection, and passed on rerun.
- CI duration: 32s (run 45096659793, 2026-11-23T01:49:36Z)

Complete: P4 (2026-11-23T01:49:36Z)

---

## Summary (filled at ship, P4)

| Metric | Value |
|--------|-------|
| Total phases completed | `5` |
| Total wall clock | `14` |
| Total agents spawned | `0` |
| Total MCP calls | `0` |
| Phases using parallelism | `0` |
| Primary tier agent calls | `0` |
| Cheaper tier agent calls | `0` |
| Self-corrections | `7` |
| Phases skipped | `none` |
