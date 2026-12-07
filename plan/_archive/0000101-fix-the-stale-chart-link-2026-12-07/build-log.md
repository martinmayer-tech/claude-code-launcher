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
| End | `2026-12-07T13:22:44Z` |
| Wall clock | `1` |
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
- Baseline: `go test ./...` passes on the base commit. No failing suite.
- Backlog pull-in: 0000095
- Link target check: the 0000089 archive holds row 1 of `## Schema changes` (component `projects`, Kind `additive`), as the proposal cites.
- P0 exchange (behaviour): Q: what is the expected behaviour? / A: the proposal points at the archived chart (entry 0000095)
- P0 exchange (acceptance): Q: what is the acceptance check? / A: `grep -rn "plan/current-initiative" src` finds no match (`## Criteria`)
- P0 exchange (version): Q: which bump? / A: patch (chart row 3)
- Design confirmation: draft-accepted (initiative) (2026-12-07T13:22:44Z)
- Complete: P0 (2026-12-07T13:22:44Z)

---

<!-- Skipped phase. A phase with no block needs a line "Skipped: P<n> ({reason})". -->

Skipped: P1 (chart row: step 3, The step changes one docs link, with the exact target in `## Decisions`)

### P2: Implement

| Field | Value |
|-------|-------|
| Start | `2026-12-07T13:22:56Z` |
| End | `2026-12-07T13:23:42Z` |
| Wall clock | `1` |
| Model tier | primary |
| Skills loaded | ravintio-implement |
| Agents spawned | `0` |
| MCP calls | `0` |
| Parallel task batches | `0` |
| Notes | `one inline unit, so nothing runs in parallel` |

- In progress: REQ-001-archived-chart-path (2026-12-07T13:22:56Z)
- RED: REQ-001-archived-chart-path (2026-12-07T13:22:56Z)
- GREEN: REQ-001-archived-chart-path (2026-12-07T13:23:02Z)
- Lint: golangci-lint run: 0 issues. (2026-12-07T13:23:03Z)
- Done: REQ-001-archived-chart-path (content, inline, none, 2026-12-07T13:23:24Z)
- Tests run: REQ-001: grep -rn "plan/current-initiative" src, and a read of schema row 1 in the target (2026-12-07T13:23:14Z)
- Deviation: `design.md` listed only `src/projects/docs/`. The `projects` component version needed `src/projects/component.yml`, so the design now lists it. The component version rose from 0.4.0 to 0.4.1.
- Living docs: unchanged, because no system state changes
- Tests run: full suite: 9 packages passed, 0 failed (2026-12-07T13:23:42Z)
- Complete: P2 (2026-12-07T13:23:42Z)

### P3: Validate and Accept

| Field | Value |
|-------|-------|
| Start | `2026-12-07T13:23:57Z` |
| End | `2026-12-07T13:24:38Z` |
| Wall clock | `1` |
| Model tier | primary |
| Skills loaded | ravintio-validate-and-accept |
| Agents spawned | `0` |
| MCP calls | `0` |
| Parallel task batches | `0` |
| Notes | `no subagent needed` |

- OS gap: local macos, CI ubuntu
- Baseline check: no failing suite on the base commit, none new
- Skipped: docs edit pass (no user-facing doc changed in P3). P4 runs `prose-check` on the changelog.
- The initiative branch has no commit since the driver cut the step branch, so the step merges nothing.
- Tests run: full suite: 9 packages passed, 0 failed (2026-12-07T13:24:21Z)
- Complete: P3 (2026-12-07T13:24:38Z)

### P4: Ship

| Field | Value |
|-------|-------|
| Start | `2026-12-07T13:24:52Z` |
| End | `2026-12-07T13:25:00Z` |
| Wall clock | `0` |
| Model tier | primary |
| Skills loaded | ravintio-ship |
| Agents spawned | `0` |
| MCP calls | `0` |
| Parallel task batches | `0` |
| Notes | `initiative step` |

- Complete: P4 (2026-12-07T13:25:00Z)

---

## Summary (filled at ship, P4)

| Metric | Value |
|--------|-------|
| Total phases completed | `4` |
| Total wall clock | `4` |
| Total agents spawned | `0` |
| Total MCP calls | `0` |
| Phases using parallelism | `0` |
| Primary tier agent calls | `0` |
| Cheaper tier agent calls | `0` |
| Self-corrections | `0` |
| Phases skipped | `P1` |
- CI duration: 91s (run 47830464320, 2026-12-07T13:28:50Z)
