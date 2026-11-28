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
| End | `` |
| Wall clock | `` |
| Model tier | primary |
| Skills loaded | ravintio-implement |
| Agents spawned | `0` |
| MCP calls | `0` |
| Parallel task batches | `0` |
| Notes | Stopped at the start for the destructive schema approvals. |

Blocked: schema change proposed at src/hub/docs/migrations/proposed-remove-hub-component.md, src/registry/docs/migrations/proposed-remove-hub-field.md, and src/lifecycle/docs/migrations/proposed-remove-hub-state-field.md (2026-11-28T13:26:42Z)
- Resolved: the human approved all three proposals on 2026-11-28, in the initiative session: "Approved all". The initiative session set each proposal's status to `approved (human, 2026-11-28)` and committed it with this line. Continue P2 with the removals. (2026-11-28T14:13:02Z)

Queue item resume-uses-repo-names: not filed. Feature 0000035 already wired `resolveRepo` to the project-name lookup in `src/cli/resume.go`, and `src/resume/docs/scope.md` holds no stale line. The agent filed backlog entry 0000061 by mistake and removed it. The id stays spent. (2026-11-28T14:14:13Z)
