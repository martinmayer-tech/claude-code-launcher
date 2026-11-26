---
title: "Feature Brief - Hub supervisor stops after failed starts"
summary: "Makes the hub supervisor stop after repeated failed starts and close the window of a failed start."
status: "approved"
version: "0.1.0"
---
# Feature Brief - Hub supervisor stops after failed starts

**Feature ID:** 0000039-hub-supervisor-stops

## Business Goal

On 2026-11-26 the supervisor filled the MacBook with Terminal windows. It retried a failing hub start every 10 minutes without end, and each failed start left a window open. After this step, the supervisor stops after 3 failed starts and closes the window of a failed start.

## Features

| Feature | User Stories | Priority | Wave |
|---------|-------------|----------|------|
| Stopped state | As a ccl user, I want the supervisor to stop after 3 starts inside the backoff window with no hub running, so that it never opens windows without end. | must-have | 1 |
| Clear on start | As a ccl user, I run `ccl hub start`, so that the supervisor resumes. | must-have | 1 |
| Failed start closes its window | As a ccl user, I want a failed start to close the window it opened, so that failures leave no windows behind. | must-have | 1 |
| Report the stopped state | As a ccl user, I read the `ccl hub ensure` output and log line, so that I know the supervisor stopped and how to fix it. | must-have | 1 |

## Waves

One wave.

## Target Architecture

### Components

| Component | Type | New or Existing | Responsibility |
|-----------|------|-----------------|---------------|
| hub | component-pack | existing | Writes the `stopped` state, opens nothing while it holds, clears it on start, and closes the window of a failed start. |
| cli | component-pack | existing | Prints the stopped state from `ccl hub ensure` and clears it in `ccl hub start`. |
| terminal | component-pack | existing | Unchanged. The hub closes windows through its interface. |

### Data Ownership

| Data Store | Owner Component | Shared With |
|------------|----------------|-------------|
| `hub-health.json` | hub | none |

### Integration Points

| From | To | Method | Contract |
|------|-----|--------|----------|
| hub | terminal | Go call | `Lister.List` and `Terminal.Close` find and close a stray hub window |
| cli | hub | Go call | `Supervisor.Ensure` returns `ActionStopped`. `hub.ClearStopped` clears the state. |

## Stack

| Concern | Decision |
|---------|----------|
| Language | Go |
| Testing | go test |
| CI | GitHub Actions |
| Build target | local |

## Scope Boundaries

### In Scope
- A `stopped` value for `state` in `hub-health.json`, with the schema version unchanged.
- `ccl hub ensure` opens nothing while the state is `stopped`, and it prints the state and the fix.
- `ccl hub start` clears the stopped state and the start history.
- A start that opens a window and then fails closes that window and counts as a start.

### Out of Scope
- A new command to report hub health.
- A change to the launchd job or its interval.
- A fix to the Terminal adapter's output parse (step 1 fixed it).

### Deferred
- None.

## Non-Functional Requirements

| NFR | Target | Measurement |
|-----|--------|-------------|
| Bounded windows | At most 3 windows open over 2 hours with a hub that never starts | CI test with an injected clock |

## Constraints and Assumptions

### Constraints
- No new Go module. The schema version stays 1, because old readers treat an unknown state as unhealthy.
- The hub writes `hub-health.json` through its own functions only.

### Assumptions
- A window that a failed `Open` leaves has a title that starts with `ccl:hub:`, and `List` shows it.

## Scenario Paths

**Happy path:** The hub never starts. After 3 starts, `ccl hub ensure` writes the stopped state and opens nothing for 2 hours. The human runs `ccl hub start` and the supervisor works again.

> The window count stays at 3 until the human starts the hub.

**First-run path:** No `hub-health.json` exists.

> `ccl hub ensure` treats the file as an empty history and starts the hub as before.

**Error / sad path:** A start opens a window and then fails.

> The start closes that window, returns the error, and counts as a start.

**Cross-session continuity:** The launchd job runs a new process each minute.

> The stopped state lives in `hub-health.json`, so every later run reads it.

## Acceptance Criteria

- [ ] With a fake hub that never starts and an injected clock, `ccl hub ensure` opens at most 3 windows over 2 hours.
- [ ] A failed start closes the window it opened.
- [ ] `ccl hub start` clears the stopped state.
- [ ] `ccl hub ensure` prints the stopped state and the fix `ccl hub start`.
