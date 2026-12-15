---
title: "Build Log - 0000130-resumed-sessions-show-once"
summary: "Working record of the pipeline run, maintained by the orchestrator."
---
# Build Log - 0000130-resumed-sessions-show-once

> Created at discovery (P0). Appended by the orchestrator at each phase boundary. Survives session changes.

## Header

| Field | Value |
|-------|-------|
| Feature ID | `0000130-resumed-sessions-show-once` |
| Pipeline start | `2026-12-15T03:20:46Z` |
| Tool | `claude-code` |
| Primary model | `claude-sonnet-5-5` |
| Cheaper model | `claude-haiku-5-5` |
| Run speed | `standard` |

---

## Phase Log

### P0: Discovery

| Field | Value |
|-------|-------|
| Start | `2026-12-15T03:20:46Z` |
| End | `PENDING` |
| Wall clock | `PENDING` |
| Model tier | primary |
| Skills loaded | ravintio-orchestrator |
| Agents spawned | `0` |
| MCP calls | `0` |
| Parallel task batches | `0` |
| Notes | initiative step 1 of 0000129 |

- Run mode: autonomous (2026-12-15T03:20:46Z).
- Run speed: standard (2026-12-15T03:20:46Z).
- Adoption mode: standard-iterative (signal: source in src/ beside plan/_archive).
- Decision applied (initiative chart): The P0 baseline would run the pack suite, which CI doesn't run
- Decision applied (initiative chart): An inline unit has no `RED:` line
- Decision applied (initiative chart): Ship order
- Decision applied (initiative chart): Lint
- Decision applied (initiative chart): A `Blocked:` line
- Decision applied (initiative chart): The form of a `Resolved:` line
- Decision applied (initiative chart): `git rm -r plan/current` refuses on staged changes at archive time
- Decision applied (initiative chart): A step finds a pack gap
- Decision applied (initiative chart): The coverage gate waits on a terminal
- Decision applied (initiative chart): Merging the initiative branch conflicts only on stamp lines: `Last updated`, a manifest's `feature`, `version`, or `updatedAt`
- Decision applied (initiative chart): Merging the initiative branch conflicts where both sides added docs content, such as rows, list items, or sentences
- Decision applied (initiative chart): Waiting for CI on the step PR
- Decision applied (initiative chart): A key the step adds
- Decision applied (initiative chart): How a session file maps to a ccl row
- Decision applied (initiative chart): The row's session id after a resume inside Claude Code
- Backlog entry 0000125 pulled in and its folder deleted.
