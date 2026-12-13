---
title: "Build Log - 0000122-project-groups"
summary: "Working record of the pipeline run, maintained by the orchestrator."
---
# Build Log - 0000122-project-groups

## Header

| Field | Value |
|-------|-------|
| Feature ID | `0000122-project-groups` |
| Pipeline start | `2026-12-10T13:00:05Z` |
| Tool | `claude-code` |
| Primary model | `claude-sonnet-5-5` |
| Cheaper model | `claude-haiku-5-5` |
| Run speed | `standard` |

---

## Phase Log

### P0: Discovery

| Field | Value |
|-------|-------|
| Start | `2026-12-10T13:00:05Z` |
| End | `2026-12-10T13:00:11Z` |
| Wall clock | `1` |
| Model tier | primary |
| Skills loaded | ravintio-orchestrator |
| Agents spawned | `0` |
| MCP calls | `0` |
| Parallel task batches | `0` |
| Notes | initiative step 4 of 0000114 |

- Run mode: autonomous (2026-12-10T13:00:05Z).
- Run speed: standard.
- Adoption mode: standard-iterative (signal: source in src/ beside plan/_archive).
- Decision applied (initiative chart): The P0 baseline would run the pack suite, which CI doesn't run.
- Decision applied (initiative chart): An inline unit has no `RED:` line.
- Decision applied (initiative chart): Ship order.
- Decision applied (initiative chart): Lint.
- Decision applied (initiative chart): A `Blocked:` line.
- Decision applied (initiative chart): The form of a `Resolved:` line.
- Decision applied (initiative chart): `git rm -r plan/current` refuses on staged changes at archive time.
- Decision applied (initiative chart): A step finds a pack gap.
- Decision applied (initiative chart): The coverage gate waits on a terminal.
- Decision applied (initiative chart): A key the step adds.
- Decision applied (initiative chart): The TUI needs a process run, such as `git`.
- Decision applied (initiative chart): Where groups live.
- Decision applied (initiative chart): The commands.
- Decision applied (initiative chart): `ccl open --group {group}`.
- Decision applied (initiative chart): Rename and remove.
- Decision applied (initiative chart): The TUI.
- Baseline: `go test -race ./...` and the CI gates passed with 0 failures, coverage 92.1% (2026-12-10T13:00:05Z).
- Scope Lock (happy path): a saved group of two projects opens one window in each folder, in order [source: draft-accepted (initiative)].
- Scope Lock (first-run path): with no `groups/` folder, `ccl group list` shows no groups and names the add command [source: draft-accepted (initiative)].
- Scope Lock (error path): one project that fails to open prints its error, the rest still open, and the command exits 1 [source: draft-accepted (initiative)].
- Scope Lock (cross-session continuity): each group write replaces the file in one rename, so an interrupted write leaves the old list [source: draft-accepted (initiative)].
- Backlog entry 0000118 pulled in and its folder deleted.
- Design confirmed: draft-accepted (initiative). Planned version 0.33.0 (minor bump from 0.32.1).
- Complete: P0 (2026-12-10T13:00:11Z)

### P1: Plan

| Field | Value |
|-------|-------|
| Start | `2026-12-10T13:00:56Z` |
| End | `2026-12-10T13:00:56Z` |
| Wall clock | `1` |
| Model tier | primary |
| Skills loaded | ravintio-plan |
| Agents spawned | `0` |
| MCP calls | `0` |
| Parallel task batches | `0` |
| Notes | inline, standard speed |

- Schema change approved (initiative chart): src/projects/docs/migrations/proposed-project-groups.md
- Complete: P1 (2026-12-10T13:00:56Z)

### P2: Implement

| Field | Value |
|-------|-------|
| Start | `2026-12-10T13:01:52Z` |
| End | `2026-12-10T13:04:28Z` |
| Wall clock | `3` |
| Model tier | primary |
| Skills loaded | ravintio-implement |
| Agents spawned | `0` |
| MCP calls | `0` |
| Parallel task batches | `0` |
| Notes | inline, sequential units per the concurrency plan |

- Note: departure from ravintio-implement. The agent runs the three code units in this session, with no TDD or improvement-loop subagents.
- In progress: u1-group-store (2026-12-10T13:01:52Z)
- RED: u1-group-store (2026-12-10T13:01:52Z)
- GREEN: u1-group-store (2026-12-10T13:02:28Z)
- Lint: u1-group-store, `golangci-lint run ./...` reported 0 issues (2026-12-10T13:02:28Z)
- Tests run: REQ-001: src/projects/group_test.go (2026-12-10T13:02:28Z)
- Done: u1-group-store (code, primary, high, 2026-12-10T13:02:28Z)
- In progress: u2-group-command (2026-12-10T13:02:28Z)
- RED: u2-group-command (2026-12-10T13:02:30Z)
- GREEN: u2-group-command (2026-12-10T13:03:07Z)
- Lint: u2-group-command, `golangci-lint run ./...` reported 0 issues (2026-12-10T13:03:07Z)
- Tests run: REQ-002: src/cli/group_test.go (2026-12-10T13:03:07Z)
- Done: u2-group-command (code, primary, high, 2026-12-10T13:03:07Z)
- In progress: u3-open-group (2026-12-10T13:03:07Z)
- RED: u3-open-group (2026-12-10T13:03:08Z)
- GREEN: u3-open-group (2026-12-10T13:03:36Z)
- Lint: u3-open-group, `golangci-lint run ./...` reported 0 issues (2026-12-10T13:03:36Z)
- Tests run: REQ-003: src/cli/open_group_test.go (2026-12-10T13:03:36Z)
- Done: u3-open-group (code, primary, high, 2026-12-10T13:03:36Z)
- In progress: u4-living-docs (2026-12-10T13:03:36Z)
- RED: u4-living-docs (2026-12-10T13:04:28Z)
- Note: u4 holds docs. Its check is `prose-check.mjs check`, which a docs unit cannot fail before the text exists.
- GREEN: u4-living-docs (2026-12-10T13:04:28Z)
- Done: u4-living-docs (content, inline, none, 2026-12-10T13:04:28Z)
- Tests run: full suite: all packages passed with the race detector, 0 failed (2026-12-10T13:04:28Z)
- Complete: P2 (2026-12-10T13:04:28Z)

### P3: Validate and Accept

| Field | Value |
|-------|-------|
| Start | `2026-12-10T13:04:28Z` |
| End | `2026-12-10T13:06:55Z` |
| Wall clock | `2` |
| Model tier | primary |
| Skills loaded | ravintio-validate-and-accept |
| Agents spawned | `1` |
| MCP calls | `0` |
| Parallel task batches | `0` |
| Notes | inline, with one docs edit pass subagent |
- RED: P3 group name message (2026-12-10T13:05:31Z)
- GREEN: P3 group name message (2026-12-10T13:05:43Z)
- Rework: REQ-001: a bad group name read as an invalid project name on the built binary (2026-12-10T13:05:43Z)
- Docs edit pass: one cycle, 11 edits in docs/ (ADR-0000043, architecture overview, component registry, decisions index, user guide), prose-check exit 0 (2026-12-10T13:05:43Z)
- RED: P3 Finder file (2026-12-10T13:06:08Z)
- GREEN: P3 Finder file (2026-12-10T13:06:20Z)
- Rework: REQ-001: a .DS_Store file in groups/ would list as a group (2026-12-10T13:06:20Z)
- Tests run: full suite: clean clone, all packages passed, 0 failed (2026-12-10T13:06:55Z)
- Complete: P3 (2026-12-10T13:06:55Z)

### P4: Ship

| Field | Value |
|-------|-------|
| Start | `2026-12-10T13:06:55Z` |
| End | `2026-12-10T13:06:55Z` |
| Wall clock | `1` |
| Model tier | primary |
| Skills loaded | ravintio-ship |
| Agents spawned | `0` |
| MCP calls | `0` |
| Parallel task batches | `0` |
| Notes | initiative step, PR before archive |

- Skipped: P4 .skips (none).
- Postmortem: plan/postmortems/2026-12-10-group-store-faults-found-in-p3.md REQ-001 (2026-12-10T13:07:21Z)

---

## Summary (filled at ship, P4)

| Metric | Value |
|--------|-------|
| Total phases completed | `5` |
| Total wall clock | `8` |
| Total agents spawned | `1` |
| Total MCP calls | `0` |
| Phases using parallelism | `0` |
| Primary tier agent calls | `1` |
| Cheaper tier agent calls | `0` |
| Self-corrections | `2` |
| Phases skipped | none |
CI duration: 456s (run 48552860783, 2026-12-10T13:16:50Z)
Blocked: PR #91 conflicts with the initiative branch (2026-12-10T13:17:44Z)
Resolved: the human added a stamp-line merge decision to the chart in PR #93 (commit dfaf933), 2026-12-10T13:22:03Z.
Decision applied (initiative chart): Merging the initiative branch conflicts only on stamp lines: `Last updated`, a manifest's `feature`, `version`, or `updatedAt`.
Blocked: PR #91 still conflicts on one line the stamp-line decision does not list, the coverage figure in src/cli/docs/test-coverage.md (2026-12-10T13:22:38Z)
Resolved: the coordinator merged the initiative branch after step 1 merged. Eight files conflicted, and each hunk kept both steps' content. The cli coverage line now reads the measured 89.2%. ADR-0000042 collided with step 1, so this step's ADR is now ADR-0000043. go test ./... passes (2026-12-10T13:39:24Z).
Postmortem: plan/postmortems/2026-12-10-docs-merge-stops-in-step-4.md (2026-12-10T13:49:00Z)
Postmortem: plan/postmortems/2026-12-10-docs-merge-stops-in-step-4.md (2026-12-10T13:49:05Z)
Blocked: CI failed on PR #91: validate-branch reports a stale plan/backlog/index.md (2026-12-10T13:49:05Z)
Resolved: the coordinator rebuilt plan/backlog/index.md with backlog-index.mjs. The summary now reads 3 entries across 2 themes (2026-12-10T13:51:52Z).
Resolved: the coordinator merged the initiative branch after step 2 merged. Docs hunks kept both steps. ADR-0000043 collided with step 2, so this step's ADR is now ADR-0000044. The cli version is 0.17.0 and its coverage line reads the measured 89.3%. go test ./... passes (2026-12-10T14:22:07Z).
