---
title: "Feature Brief - Hub reads the update status file"
summary: "Makes ccl hub start read the status file that lifecycle writes, with one shared name."
status: "approved"
version: "0.1.0"
---
# Feature Brief - Hub reads the update status file

**Feature ID:** 0000037-hub-reads-update-status

## Business Goal

`ccl hub start` never shows the result of the last update. The hub reads `update-status.json` and `lifecycle` writes `update.json`. After this step, `ccl hub start` prints the status that `lifecycle` wrote, and the file name lives in one place.

## Features

| Feature | User Stories | Priority | Wave |
|---------|-------------|----------|------|
| Shared status path | As a ccl developer, I take the status file path from `lifecycle`, so that the hub and the job cannot drift apart. | must-have | 1 |
| Hub shows the update status | As a ccl user, I run `ccl hub start`, so that I see the result of the last update. | must-have | 1 |
| Correct docs | As a ccl developer, I read the hub docs, so that they name the file that `lifecycle` writes. | should-have | 1 |

## Waves

One wave.

## Target Architecture

### Components

| Component | Type | New or Existing | Responsibility |
|-----------|------|-----------------|---------------|
| lifecycle | component-pack | existing | Owns and writes `update.json`. Exports its path. |
| hub | component-pack | existing | Reads the status text at start. Docs change only. |
| cli | component-pack | existing | Wires the hub starter with the lifecycle path. |

### Data Ownership

| Data Store | Owner Component | Shared With |
|------------|----------------|-------------|
| `update.json` | lifecycle | hub (read only) |

### Integration Points

| From | To | Method | Contract |
|------|-----|--------|----------|
| cli | lifecycle | Go call | `StatusPath(dir)` returns the status file path |

## Stack

| Concern | Decision |
|---------|----------|
| Language | Go |
| Testing | go test |
| CI | GitHub Actions |
| Build target | local |

## Scope Boundaries

### In Scope
- Export the status path from `lifecycle`, and call it from `src/cli/hub.go`.
- Fix the file name in the hub and cli tests and in the hub docs.

### Out of Scope
- Change the status file schema.
- Format the status text. The hub prints the cleaned text as it finds it.

### Deferred
- A readable summary line in place of the raw JSON. This blocks nothing.

## Non-Functional Requirements

| NFR | Target | Measurement |
|-----|--------|-------------|
| Correctness | A status that `lifecycle` writes shows in `ccl hub start` | CI test with fakes |

## Constraints and Assumptions

### Constraints
- No new Go module. No schema change. The hub never writes the status file.

### Assumptions
- `hub` may import `lifecycle`. `src/hub/supervisor.go` already does (chart decision).

## Scenario Paths

**Happy path:** A job writes `update.json`. `ccl hub start` prints its text as the update status.

> The hub prints the status that `lifecycle` wrote.

**First-run path:** No update has run.

> No file exists, so `ccl hub start` prints no status line.

**Error / sad path:** The status path is unreadable.

> `ccl hub start` fails before it opens a window, as today.

**Cross-session continuity:** A job writes the file atomically.

> The hub reads a whole file or none.

## Acceptance Criteria

- [ ] A test writes a status through `lifecycle` and checks that `ccl hub start` with fakes prints it.
- [ ] `src/cli/hub.go` takes the path from `lifecycle`, not from a string literal.
- [ ] No hub doc or manifest names `update-status.json`.
