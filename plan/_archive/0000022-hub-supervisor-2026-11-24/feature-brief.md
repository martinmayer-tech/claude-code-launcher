---
title: "Feature Brief - Hub supervisor"
summary: "ccl hub ensure and a login launch agent that reopen a missing hub, with a limit of three starts in ten minutes."
status: "approved"
version: "0.11.0"
---
# Feature Brief - Hub supervisor

**Feature ID:** 0000022-hub-supervisor

## Business Goal

If the hub window closes or crashes, the phone loses its only way in. The hub must come back with no action from the human. It must also stop retrying when it keeps failing, and it must never race an update.

## Features

| Feature | User Stories | Priority | Wave |
|---------|-------------|----------|------|
| Ensure the hub | As a phone user, I want a missing hub to reopen, so that the phone keeps its way in. | must-have | 1 |
| Back off | As an operator, I want the supervisor to stop after three starts in ten minutes, so that a broken hub does not open windows without end. | must-have | 1 |
| Respect the update lock | As an operator, I want the supervisor to skip while an update job runs, so that it never races the update. | must-have | 1 |
| Login launch agent | As a phone user, I want a launch agent to run the check at login and on a timer, so that no one has to run it. | must-have | 1 |

## Waves

One wave. The four features ship together.

## Target Architecture

### Components

| Component | Type | New or Existing | Responsibility |
|-----------|------|-----------------|---------------|
| hub | component-pack | existing | Check the hub, back off, write `hub-health.json`, and write the launch agent plist. |
| lifecycle | component-pack | existing | Export the job lock and a check for an open job. |
| cli | component-pack | existing | Register `ccl hub ensure` and `ccl hub agent install` and `remove`. |
| registry | component-pack | existing | Holds the hub entry. Unchanged. |
| terminal | component-pack | existing | Opens the window. Unchanged. |

### Data Ownership

| Data Store | Owner Component | Shared With |
|------------|----------------|-------------|
| `sessions.json` | registry | none. `hub` writes through the registry API. |
| `job.json`, `job.lock` | lifecycle | `hub` takes the lock through an exported call and never reads the job file. |
| `hub-health.json` | hub | none |
| `update.json` | lifecycle | none. `hub` does not read or write it. |
| The launch agent plist | hub | none |

### Integration Points

| From | To | Method | Contract |
|------|-----|--------|----------|
| cli | hub | Go package call | `hub.Supervisor.Ensure`, `hub.Agent.Install`, `hub.Agent.Remove` |
| hub | lifecycle | Go package call | `lifecycle.TakeLock` and `lifecycle.JobOpen` |
| hub | hub (Starter) | Go call | `Starter.Running` and `Starter.Start` |
| hub | launchd | `launchctl` through `lifecycle.Runner` | `bootstrap` and `bootout` |

## Stack

| Concern | Decision |
|---------|----------|
| Language | Go, with the standard library only |
| Runtime | Go binary on macOS |
| Framework | none |
| Frontend | none |
| Database | none |
| ORM | none |
| Testing | `testing` from the standard library |
| IaC | none |
| Cloud | none |
| Compute | none |
| CI | GitHub Actions on `macos-latest` |
| Build target | local |

## Scope Boundaries

### In Scope
- `ccl hub ensure`, with `--json`.
- The check of registry entry, tty, and process before any start.
- The backoff of 3 starts in 10 minutes, and the `hub unhealthy` state in `hub-health.json`.
- The lifecycle lock around each ensure, and a skip while a job is open.
- `ccl hub agent install` and `ccl hub agent remove`, which write and load a login launch agent that runs `ccl hub ensure` at load and every 60 seconds.
- Component docs and living docs.

### Out of Scope
- Sleep management. The human's own `caffeinate` keeps the Mac awake.
- Calling the agent install from `ccl install`. Step 12 owns install.
- Changing the hub folder, the allowlist, or the update status files.
- A real-window run of the supervisor.

### Deferred
- None.

## Non-Functional Requirements

| NFR | Target | Measurement |
|-----|--------|-------------|
| Test coverage | 80% of statements or more | `go tool cover -func` total in CI |
| Dependencies | Zero third-party Go modules | `go.mod` holds no `require` line |
| Safety | The hub allowlist stays exact | `TestReq001AllowlistExact` still passes |
| Privacy | `hub-health.json` has mode `0600` in a `0700` folder and holds no URL or token | Test of the file mode and fields |

## Constraints and Assumptions

### Constraints
- Standard library only (ADR-0000001).
- The command file lives in `src/cli/` and registers from `init` (ADR-0000002).
- `hub` imports `lifecycle`, and `lifecycle` never imports `hub`.

### Assumptions
- A launchd user agent in the `gui/{uid}` domain can open a Terminal window.
- A launchd job runs `ccl hub ensure` every 60 seconds with `StartInterval`.
- The `ccl` binary path is stable for the agent. Step 12 owns install.

## Scenario Paths

**Happy path:**

> The hub window closes. Within a minute, the agent runs `ccl hub ensure`. The check finds no process on the hub tty, takes the lock, and resumes the hub session in a new window.

**First-run path:**

> No registry file and no `hub-health.json` exist. `ccl hub ensure` finds no hub entry and starts the hub through `Start`, which creates the entry. It records the start in `hub-health.json`.

**Error / sad path:**

> The hub fails to stay up. The fourth check within 10 minutes finds three recorded starts. It writes `hub unhealthy` to `hub-health.json`, opens nothing, and exits 1.

**Cross-session continuity:**

> An update job has the lock. `ccl hub ensure` opens nothing and exits 0 with a skip reason. The update job reopens the hub itself. After the job ends, the next timer run checks the hub as usual.

## Acceptance Criteria

- [ ] With fakes, a missing hub reopens once.
- [ ] A running hub opens no window.
- [ ] A fourth failure within 10 minutes writes `hub unhealthy` and opens nothing.
- [ ] While another process holds the lifecycle lock or a job is open, `ccl hub ensure` opens nothing.
- [ ] `ccl hub agent install` writes a plist with `RunAtLoad` and `StartInterval`, and the program arguments `hub ensure`. `remove` deletes it.
- [ ] Statement coverage is 80% or more.
