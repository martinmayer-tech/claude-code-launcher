---
title: "Build Log - 0000053-remove-hub"
summary: "Working record of the pipeline run, maintained by the orchestrator."
---
# Build Log - 0000053-remove-hub

> Created at discovery (P0). Appended by the orchestrator at each phase boundary. Survives session changes.

## Header

| Field | Value |
|-------|-------|
| Feature ID | `0000053-remove-hub` |
| Pipeline start | `2026-11-28T13:23:28Z` |
| Tool | `claude-code` |
| Primary model | `claude-sonnet-5-5` |
| Cheaper model | `claude-haiku-5-5` |
| Run speed | `standard` |

---

## Phase Log

### P0: Discovery

| Field | Value |
|-------|-------|
| Start | `2026-11-28T13:23:28Z` |
| End | `2026-11-28T13:24:45Z` |
| Wall clock | `1` |
| Model tier | primary |
| Skills loaded | ravintio-orchestrator |
| Agents spawned | `0` |
| MCP calls | `0` |
| Parallel task batches | `0` |
| Notes | Initiative 0000041 step 5. Run mode autonomous (initiative). |

Run mode: autonomous (2026-11-28T13:23:28Z)

Adoption mode: standard-iterative (signal: source in `src/` beside an archive in `plan/_archive/`)

Version: last known 0.16.0, step bump minor (planned 0.17.0). The merge queue sets the released version.

Decision applied (initiative chart): The P0 baseline would run the pack suite, which CI doesn't run

Decision applied (initiative chart): Two steps conflict on the same file

Decision applied (initiative chart): A step breaks a command that someone may use

Decision applied (initiative chart): Old hub files from an earlier install

Decision applied (initiative chart): `close --all` and `snapshot` exclude the hub

Decision applied (initiative chart): `ccl doctor` has hub checks

Queue item resume-uses-repo-names: not written. Step 3 already did the work. `resolveRepo` in `src/cli/resume.go` calls `projectByName`, and `src/cli/resume_test.go` covers a short name, an ambiguous name, and an unknown name. Step 5 corrects the stale line in `src/resume/docs/scope.md` instead.

Scope Lock (happy path): After `ccl install` on a Mac with the old hub, launchd holds no hub job. The data folder holds no hub files. [source: draft-accepted (initiative)]

Scope Lock (first-run path): On a Mac that never ran the hub, `ccl install` finds nothing to remove and succeeds. [source: draft-accepted (initiative)]

Scope Lock (error path): If a removal step fails, `ccl install` reports the exact error and exits non-zero. A missing file or job is no error. [source: draft-accepted (initiative)]

Scope Lock (cross-session continuity): An old `sessions.json` that holds `"hub": true` still loads. The entry becomes an ordinary session. [source: draft-accepted (initiative)]

Scope Lock complete. All four scenario paths captured.


Deviation: discovery found `Session.Hub` in `job.json`, a destructive change that the chart does not list. The step proposes its removal beside the two listed changes.

Design confirmed: draft-accepted (initiative) (2026-11-28T13:24:40Z)

Complete: P0 (2026-11-28T13:24:45Z)

### P1: Plan

| Field | Value |
|-------|-------|
| Start | `2026-11-28T13:24:45Z` |
| End | `2026-11-28T13:26:42Z` |
| Wall clock | `2` |
| Model tier | primary |
| Skills loaded | ravintio-plan |
| Agents spawned | `0` |
| MCP calls | `0` |
| Parallel task batches | `0` |
| Notes | The agent wrote the artifacts inline. Autonomous run, so no gate stop. |

Complete: P1 (2026-11-28T13:26:42Z)

### P2: Implement

| Field | Value |
|-------|-------|
| Start | `2026-11-28T13:26:42Z` |
| End | `2026-11-28T14:39:06Z` |
| Wall clock | `72` |
| Model tier | primary |
| Skills loaded | ravintio-implement |
| Agents spawned | `1` |
| MCP calls | `0` |
| Parallel task batches | `0` |
| Notes | The agent wrote the code and tests inline, then sent the doc updates to one subagent. The agent skipped the per-requirement RED check and the refactor subagent, because the change deletes code and rewrites tests. |

Blocked: schema change proposed at src/hub/docs/migrations/proposed-remove-hub-component.md, src/registry/docs/migrations/proposed-remove-hub-field.md, and src/lifecycle/docs/migrations/proposed-remove-hub-state-field.md (2026-11-28T13:26:42Z)
- Resolved: the human approved all three proposals on 2026-11-28, in the initiative session: "Approved all". The initiative session set each proposal's status to `approved (human, 2026-11-28)` and committed it with this line. Continue P2 with the removals. (2026-11-28T14:13:02Z)

Queue item resume-uses-repo-names: not filed. Feature 0000035 already wired `resolveRepo` to the project-name lookup in `src/cli/resume.go`, and `src/resume/docs/scope.md` holds no stale line. The agent filed backlog entry 0000061 by mistake and removed it. The id stays spent. (2026-11-28T14:14:13Z)

Complete: P2 (2026-11-28T14:39:06Z)

### P3: Validate and Accept

| Field | Value |
|-------|-------|
| Start | `2026-11-28T14:39:06Z` |
| End | `2026-11-28T14:39:06Z` |
| Wall clock | `0` |
| Model tier | primary |
| Skills loaded | ravintio-validate-and-accept |
| Agents spawned | `0` |
| MCP calls | `0` |
| Parallel task batches | `0` |
| Notes | One self-correction: `golangci-lint` flagged QF1002 in `CloseAll`, and the agent fixed it. The pack suite `ravintio-zero/tests/run-tests.sh` is not this repo's test command, so the agent ran `go test -race ./...` and a clean-clone run instead. The docs edit pass ran `prose-check.mjs` over the repo (exit 0) and sent no subagent. |

OS gap: local macos, CI ubuntu

Complete: P3 (2026-11-28T14:39:06Z)

### P4: Ship

| Field | Value |
|-------|-------|
| Start | `2026-11-28T14:39:06Z` |
| End | `2026-11-28T14:39:19Z` |
| Wall clock | `1` |
| Model tier | primary |
| Skills loaded | ravintio-ship |
| Agents spawned | `0` |
| MCP calls | `0` |
| Parallel task batches | `0` |
| Notes | Initiative step. The merge queue sets the version. |

Complete: P4 (2026-11-28T14:39:19Z)

---

## Summary (filled at ship, P4)

| Metric | Value |
|--------|-------|
| Total phases completed | `5` |
| Total wall clock | `76` |
| Total agents spawned | `1` |
| Total MCP calls | `0` |
| Phases using parallelism | `0` |
| Primary tier agent calls | `0` |
| Cheaper tier agent calls | `1` |
| Self-corrections | `1` |
| Phases skipped | `none` |

- Postmortem: plan/postmortems/2026-11-28-destructive-schema-stop-in-step-5.md (2026-11-28T14:39:36Z)

Blocked: CI did not start on PR #39. GitHub reports "recent account payments have failed or your spending limit needs to be increased" for every job. The local checks pass (2026-11-28T14:41:47Z)
- Resolved: the human made the repo public on 2026-11-28, so Actions runs without the paid allowance. The initiative session reran the failed jobs. `gates`, `prose`, and `validate-branch` pass on PR #39. Continue to the merge. (2026-11-28T16:32:00Z)

- Ready: PR #39 passes `gates`, `prose`, and `validate-branch`. The merge-guard stops the step from merging. The agent wrote 39 to the step's `ready` file for the merge queue (2026-11-28T16:34:50Z)
- Archive: the initiative session archived this folder at delivery, because the step merged before its closing push (2026-11-28T16:40:30Z)
