---
title: "Build Log - 0000066-tui-piyo-and-waiting"
summary: "Working record of the pipeline run, maintained by the orchestrator."
---
# Build Log - 0000066-tui-piyo-and-waiting

> Created at discovery (P0). Appended by the orchestrator at each phase boundary. Survives session changes.

## Header

| Field | Value |
|-------|-------|
| Feature ID | `0000066-tui-piyo-and-waiting` |
| Pipeline start | `2026-11-29T19:39:42Z` |
| Tool | `claude-code` |
| Primary model | `claude-sonnet-5-5` |
| Cheaper model | `claude-haiku-5-5` |
| Run speed | `standard` |

---

## Phase Log

### P0: Discovery

| Field | Value |
|-------|-------|
| Start | `2026-11-29T19:39:42Z` |
| End | `2026-11-29T19:40:36Z` |
| Wall clock | `1` |
| Model tier | primary |
| Skills loaded | ravintio-orchestrator |
| Agents spawned | `0` |
| MCP calls | `0` |
| Parallel task batches | `0` |
| Notes | Initiative 0000063 step 3. Run mode autonomous (initiative). |

Run mode: autonomous (2026-11-29T19:39:42Z)

Adoption mode: standard-iterative (signal: source in `src/` beside an archive in `plan/_archive/`)

Version: last known 0.20.0, step bump minor (planned 0.21.0). The merge queue sets the released version.

Queue: no item names step 3.

Migration pending: none applies. Files 0004 to 0009 sit outside `_done/`, and the ledger in `plan/state/migrations.md` lists each as done.

Decision applied (initiative chart): The P0 baseline would run the pack suite, which CI doesn't run

Decision applied (initiative chart): A step breaks a command that someone may use

Decision applied (initiative chart): An inline unit has no `RED:` line

Decision applied (initiative chart): Ship order

Decision applied (initiative chart): Lint

Decision applied (initiative chart): `freeze` is not installed

Decision applied (initiative chart): The `brew` install of `freeze` fails

Decision applied (initiative chart): TUI images

Decision applied (initiative chart): Window capture fails

Decision applied (initiative chart): The update key

Decision not applicable (initiative chart): Claude Code reports no waiting state: Claude Code 2.1.332 reports `waiting` in `~/.claude/sessions/{pid}.json`, so the waiting state ships.

Baseline: `go test ./...` passes on the base commit. `plan/current/baseline-failures.md` reads `None.`

Pulled in: backlog entry 0000061, folder deleted with the index regenerated.

Scope Lock (happy path): The human presses `u` twice. Piyo shows an egg while the job runs, then hatches, and the status line reports the outcome. [source: draft-accepted (initiative)]

Scope Lock (first-run path): With no `update.json` and no Claude Code session files, the TUI shows the same screen as before. No session reads `waiting`. [source: draft-accepted (initiative)]

Scope Lock (error path): If `Update` fails, the status line shows the error and Piyo does not play. An unreadable session file leaves the status as `running`. [source: draft-accepted (initiative)]

Scope Lock (cross-session continuity): Old `sessions.json` files hold no `waiting` value and load as before. A job that outlives the TUI shows no Piyo in a new TUI. [source: draft-accepted (initiative)]

Scope Lock complete. All four scenario paths captured.

Design confirmed: draft-accepted (initiative) (2026-11-29T19:40:36Z)

Complete: P0 (2026-11-29T19:40:36Z)

### P1: Plan

| Field | Value |
|-------|-------|
| Start | `2026-11-29T19:42:37Z` |
| End | `2026-11-29T19:42:37Z` |
| Wall clock | `0` |
| Model tier | primary |
| Skills loaded | ravintio-plan |
| Agents spawned | `0` |
| MCP calls | `0` |
| Parallel task batches | `0` |
| Notes | The agent writes the artifacts inline. Autonomous run, so no gate stop. |

Complete: P1 (2026-11-29T19:42:37Z)

### P2: Implement

| Field | Value |
|-------|-------|
| Start | `2026-11-29T19:42:49Z` |
| End | `2026-11-29T19:47:38Z` |
| Wall clock | `5` |
| Model tier | primary |
| Skills loaded | ravintio-implement |
| Agents spawned | `0` |
| MCP calls | `0` |
| Parallel task batches | `0` |
| Notes | The agent builds the units inline, in sequence. |

- In progress: U-registry (2026-11-29T19:42:49Z)
- RED: U-registry (the registry package did not build: no StatusWaiting, SessionStateReader, or WithSessionStates) (2026-11-29T19:43:15Z)
- GREEN: U-registry (the registry and lifecycle tests pass, and golangci-lint reports 0 issues) (2026-11-29T19:43:55Z)
- Tests run: REQ-002, REQ-003: src/registry/reconcile_test.go, src/lifecycle/job_test.go (2026-11-29T19:43:55Z)
- Done: U-registry (inline, primary, none, 2026-11-29T19:43:55Z)
- In progress: U-tui (2026-11-29T19:43:59Z)
- RED: U-tui (the tui tests did not build: no UpdateState, Update, UpdateStatus, piyoEgg, or hatchTicks) (2026-11-29T19:45:54Z)
- GREEN: U-tui (go test ./... passes and golangci-lint reports 0 issues) (2026-11-29T19:45:54Z)
- Tests run: REQ-001, REQ-002: src/tui/model_test.go, src/tui/characters_test.go, src/cli/tui_test.go (2026-11-29T19:45:54Z)
- Done: U-tui (inline, primary, none, 2026-11-29T19:45:54Z)

Deviation: the key help label `switch list` became `switch`, so the footer with the new `u update` entry still shows `q quit` at 100 columns. Five existing assertions moved from `exited` to `waiting` for sleepy Mochi, because `exited` now has its own face.
- In progress: U-docs (2026-11-29T19:47:38Z)
- RED: U-docs (no failing test observed: the unit edits prose and renders images from the capture test) (2026-11-29T19:47:38Z)
- GREEN: U-docs (go test -race ./... passes, coverage 91.3%, govulncheck reports none, 15 PNG images render with freeze v0.2.2) (2026-11-29T19:47:38Z)
- Tests run: full suite: all packages pass with the race detector (2026-11-29T19:47:38Z)
- Done: U-docs (inline, primary, none, 2026-11-29T19:47:38Z)

Check: assumption A-001 holds on this Mac. One registry entry has a Claude Code session file with the same sessionId, and the file reports a status.

Finding: the freeze font draws the kaomoji glyph '｡' as a box and shifts a border on a wide character. The captured text is right. The PR notes the gap.

Pulled in: backlog entry 0000061 in full, because Claude Code reports a waiting state. The step deleted the folder.

Complete: P2 (2026-11-29T19:47:38Z)

### P3: Validate and Accept

| Field | Value |
|-------|-------|
| Start | `2026-11-29T19:47:57Z` |
| End | `2026-11-29T19:49:03Z` |
| Wall clock | `1` |
| Model tier | primary |
| Skills loaded | ravintio-validate-and-accept |
| Agents spawned | `0` |
| MCP calls | `0` |
| Parallel task batches | `0` |
| Notes | The agent runs the checks inline. Autonomous run, so the evidence goes in the PR. |

Tests run: full suite: all packages pass in a clean clone and with the race detector (2026-11-29T19:49:03Z)

Baseline: no new failing suite. The baseline lists none.

Skipped: docs edit pass subagent (the agent ran prose-check.mjs on the 5 changed docs and it exited 0, with no cycle needed)

Complete: P3 (2026-11-29T19:49:03Z)

### P4: Ship

| Field | Value |
|-------|-------|
| Start | `2026-11-29T19:49:14Z` |
| End | `2026-11-29T19:49:25Z` |
| Wall clock | `0` |
| Model tier | primary |
| Skills loaded | ravintio-ship |
| Agents spawned | `0` |
| MCP calls | `0` |
| Parallel task batches | `0` |
| Notes | Initiative step. The merge queue sets the version and merges. |

Complete: P4 (2026-11-29T19:49:31Z)

CI duration: 67s (run 46303118775, 2026-11-29T19:51:29Z)

---

## Summary (filled at ship, P4)

| Metric | Value |
|--------|-------|
| Total phases completed | `5` |
| Total wall clock | `9` |
| Total agents spawned | `0` |
| Total MCP calls | `0` |
| Phases using parallelism | `0` |
| Primary tier agent calls | `0` |
| Cheaper tier agent calls | `0` |
| Self-corrections | `0` |
| Phases skipped | none |
