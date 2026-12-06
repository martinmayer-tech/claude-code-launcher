---
title: "Build Log - 0000093-fix-the-stale-initiative-link"
summary: "Working record of the pipeline run, maintained by the orchestrator."
---
# Build Log - 0000093-fix-the-stale-initiative-link

## Header

| Field | Value |
|-------|-------|
| Feature ID | `0000093-fix-the-stale-initiative-link` |
| Pipeline start | `2026-12-05T01:46:36Z` |
| Tool | `claude-code` |
| Primary model | `claude-sonnet-5-5` |
| Cheaper model | `claude-haiku-5-5` |
| Run speed | `standard` |

---

## Phase Log

### P0: Discovery

| Field | Value |
|-------|-------|
| Start | `2026-12-05T01:46:36Z` |
| End | `2026-12-06T02:23:18Z` |
| Wall clock | `1477` |
| Model tier | primary |
| Skills loaded | ravintio-orchestrator |
| Agents spawned | `0` |
| MCP calls | `0` |
| Parallel task batches | `0` |
| Notes | `initiative step 4, light track` |

- Run mode: autonomous (2026-12-05T01:46:36Z)
- Adoption mode: standard-iterative (source in `src/` beside an archive)
- Decision applied (initiative chart): The P0 baseline would run the pack suite, which CI doesn't run
- Decision applied (initiative chart): An inline unit has no `RED:` line
- Decision applied (initiative chart): Ship order
- Decision applied (initiative chart): Lint
- Decision applied (initiative chart): A `Blocked:` line
- Decision applied (initiative chart): A step finds a pack gap
- Decision not applicable (initiative chart): The link target: the 0000076 chart holds no registry schema row. The cited row is in the 0000063 chart.
- Baseline: every CI gate passes on the base commit. Coverage is 92.1%.
- Backlog pull-in: 0000088
- Queue: no item names step 4
- Version planned: 0.25.1 (patch on 0.25.0). The merge queue sets the released version.
- P0 exchange (behaviour): Q: what is the expected behaviour? / A: the registry proposal points at the archived chart (entry 0000088)
- P0 exchange (acceptance): Q: what is the acceptance check? / A: `grep -rn "plan/current-initiative" src` finds no match (`## Criteria`)
- P0 exchange (version): Q: which bump? / A: patch (chart row 4)
- Blocked: the pre-approved link target is wrong. The chart row names the 0000076 archive, but the cited schema row is in the 0000063 archive. No `## Decisions` row covers another target. (2026-12-05T01:46:37Z)
- Resolved: the human approved the corrected target on 2026-12-05 in the initiative session with "go". Point the link at `plan/_archive/0000063-cli-help-and-tui-v2-initiative-2026-11-29/initiative.md`, which holds schema row 3. This line replaces the target in chart row 4. Continue P0. (2026-12-05T02:04:01Z)
- Postmortem: plan/postmortems/2026-12-05-wrong-link-target-stop-in-step-4.md (2026-12-06T02:23:00Z)
- Design confirmation: draft-accepted (initiative) (2026-12-06T02:23:18Z)
- Complete: P0 (2026-12-06T02:23:18Z)

---

Skipped: P1 (chart row: step 4, The step changes one docs link, with the exact target in `## Decisions`.)

### P2: Implement

| Field | Value |
|-------|-------|
| Start | `2026-12-06T02:23:38Z` |
| End | `2026-12-06T02:24:29Z` |
| Wall clock | `1` |
| Model tier | primary |
| Skills loaded | ravintio-implement |
| Agents spawned | `0` |
| MCP calls | `0` |
| Parallel task batches | `0` |
| Notes | `one inline unit, so nothing runs in parallel` |

- In progress: REQ-001-archived-chart-path (2026-12-06T02:23:38Z)
- RED: REQ-001-archived-chart-path (2026-12-06T02:23:38Z)
- GREEN: REQ-001-archived-chart-path (2026-12-06T02:23:38Z)
- Lint: golangci-lint run: 0 issues. (2026-12-06T02:23:40Z)
- Done: REQ-001-archived-chart-path (content, inline, none, 2026-12-06T02:23:40Z)
- Tests run: REQ-001: grep -rn "plan/current-initiative" src, and a read of schema row 3 in the target (2026-12-06T02:23:40Z)
- Living docs: unchanged, because no system state changes
- Tests run: full suite: 664 passed, 0 failed (2026-12-06T02:24:29Z)
- Complete: P2 (2026-12-06T02:24:29Z)

### P3: Validate and Accept

| Field | Value |
|-------|-------|
| Start | `2026-12-06T02:24:29Z` |
| End | `2026-12-06T02:26:00Z` |
| Wall clock | `2` |
| Model tier | primary |
| Skills loaded | ravintio-validate-and-accept |
| Agents spawned | `1` |
| MCP calls | `0` |
| Parallel task batches | `0` |
| Notes | `docs edit pass in one subagent, primary tier` |

- OS gap: local macos, CI ubuntu
- Docs edit pass: removed one full stop from a list item in the changelog. prose-check exit 0.
- Merged origin/initiative/0000089-ccl-backlog-sweep at 5e516e6 and regenerated plan/backlog/index.md (2026-12-06T02:26:00Z)
- Tests run: full suite: 671 passed, 0 failed (2026-12-06T02:26:00Z)
- Complete: P3 (2026-12-06T02:26:00Z)

### P4: Ship

| Field | Value |
|-------|-------|
| Start | `2026-12-06T02:26:00Z` |
| End | `2026-12-06T02:26:09Z` |
| Wall clock | `0` |
| Model tier | primary |
| Skills loaded | ravintio-ship |
| Agents spawned | `0` |
| MCP calls | `0` |
| Parallel task batches | `0` |
| Notes | `initiative step` |
- Complete: P4 (2026-12-06T02:26:09Z)
- CI duration: 114s (run 47598262082, 2026-12-06T02:28:56Z)

---

## Summary (filled at ship, P4)

| Metric | Value |
|--------|-------|
| Total phases completed | `4` |
| Total wall clock | `1480` |
| Total agents spawned | `1` |
| Total MCP calls | `0` |
| Phases using parallelism | `0` |
| Primary tier agent calls | `1` |
| Cheaper tier agent calls | `0` |
| Self-corrections | `0` |
| Phases skipped | `P1` |
