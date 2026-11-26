---
title: "ADR 0000021: Lifecycle exports the status file path"
summary: "lifecycle exports StatusPath so that the hub wiring reads the file that the update job writes."
status: "accepted"
component: "lifecycle"
version: "0.1.0"
---
# ADR-0000021 - Lifecycle exports the status file path

**Skill:** [plan](../skills/ravintio-plan/SKILL.md)
**Feature:** 0000037-hub-reads-update-status
**Component:** lifecycle
**File:** `docs/adr/0000021-lifecycle-exports-the-status-path.md`
**Date:** 2026-11-26

## Context

Steps 9 and 10 of the first initiative ran in parallel and chose different names for the update status file. `lifecycle` writes `update.json`. `src/cli/hub.go` reads `update-status.json`. Nothing wrote the second name, so the hub never printed a status.

## Decision

`lifecycle` owns the name. It exports `StatusPath(dir string) string` and uses one constant for the name in `writeStatus`, `ReadStatus`, and `StatusPath`. `src/cli/hub.go` calls `StatusPath` for the hub's `StatusFile`. The `hub` package keeps its `StatusFile` field and imports nothing new.

## Alternatives Considered

| Alternative | Pros | Cons | Why Rejected |
|-------------|------|------|-------------|
| Rename the file in `cli` only | One line | The two names can drift again | Fixes the symptom |
| Export a bare constant | No function | Callers join the path themselves | A function keeps the join in one place |
| Make `hub` call `lifecycle.ReadStatus` | Typed read | Changes the `hub` contract and its tests | Larger than the fault |

## Affected Components

| Component | Impact |
|-----------|--------|
| lifecycle | New exported function. No schema change. |
| cli | Calls `StatusPath` in the hub wiring. |
| hub | Docs and test file names only. |

## Consequences

**Positive:**
- One place owns the file name.

**Negative:**
- `cli` depends on one more `lifecycle` export.

**Risks:**
- The hub prints raw JSON until a summary line exists.

## Related ADRs

- None.

## Supersedes

- None.
