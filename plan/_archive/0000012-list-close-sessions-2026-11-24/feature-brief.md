---
title: "Feature Brief - List and close sessions"
summary: "ccl list and ccl close, which show the recorded sessions and close one or all of them without losing work."
status: "approved"
version: "0.7.0"
---
# Feature Brief - List and close sessions

**Feature ID:** 0000012-list-close-sessions

## Business Goal

The human needs to see the open sessions and close one or all of them without losing work. A close asks Claude Code to exit and keeps the session id, so `ccl resume` can reopen the session later. Snapshot and restore in step 8 reuse the close path.

## Features

| Feature | User Stories | Priority | Wave |
|---------|-------------|----------|------|
| List sessions | As an operator, I run `ccl list`, so that I see each session and whether it still runs. | must-have | 1 |
| Close one session | As an operator, I run `ccl close {name}`, so that the session exits cleanly and its window closes. | must-have | 1 |
| Close all sessions | As an operator, I run `ccl close --all`, so that every session except the hub exits. | must-have | 1 |
| Window listing and typing | As a maintainer, I need the terminal adapter to list windows and type a line, so that list and close work on real Terminal. | must-have | 1 |

## Waves

One wave. The four features ship together.

## Target Architecture

### Components

| Component | Type | New or Existing | Responsibility |
|-----------|------|-----------------|---------------|
| sessions | component-pack | existing | Gain the list view and the close state machine. |
| cli | component-pack | existing | Register `ccl list` and `ccl close`, and print the results. |
| terminal | component-pack | existing | Gain `List` and `Send` on the adapter and the fake, and a launcher cleanup by title. |
| registry | component-pack | existing | Reconcile and mark entries. Unchanged. |

### Data Ownership

| Data Store | Owner Component | Shared With |
|------------|----------------|-------------|
| `sessions.json` | registry | none. `sessions` writes it through the registry API. |

### Integration Points

| From | To | Method | Contract |
|------|-----|--------|----------|
| cli | sessions | Go package call | `sessions.Lister.List` and `sessions.Closer.Close` |
| sessions | terminal | Go interface call | `Close`, `List`, and `Send` |
| sessions | registry | Go package call | `Reconcile`, `List`, and `Update` |
| sessions | operating system | `ps` and `kill` | Read the processes on a tty and send `SIGTERM` |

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
- `ccl list [--json]`, with the status that the registry reconciles.
- `ccl close {name}` and `ccl close --all`, with `--json`.
- A close that accepts a registry name only.
- The tty check that runs before the close types anything.
- A close timeline of `/exit`, a 15 second wait, `SIGTERM`, and a wait for no `claude` process.
- An injected clock, so tests use no real timers.
- `List` and `Send` on the terminal adapter, with two fixed AppleScript files.
- A launcher cleanup when a window closes from a list result.
- The entry marked `exited`, with the session id kept.

### Out of Scope
- A short name or prefix in `ccl close`. The command takes a registry name only.
- Snapshot, close all with restore, and the job state. Step 8 owns them.
- The hub flag. Step 10 sets it, and `--all` already skips an entry that holds it.
- Resume by short name (backlog entry 0000027).

### Deferred
- None.

## Non-Functional Requirements

| NFR | Target | Measurement |
|-----|--------|-------------|
| Test coverage | 80% of statements or more | `go tool cover -func` total in CI |
| Dependencies | Zero third-party Go modules | `go.mod` holds no `require` line |
| Safety | A close types nothing unless the tty runs the expected session | Test `TestReq002WrongProcessRefuses` fails if it does |
| Test speed | No test waits on a real timer | The close tests use an injected clock |

## Constraints and Assumptions

### Constraints
- Standard library only (ADR-0000001).
- Each command file registers from `init` in `src/cli/` (ADR-0000002).
- `sessions` imports `terminal` and `registry`, and never the reverse.

### Assumptions
- Claude Code exits when it reads `/exit` on its terminal input.
- `ps -t {tty}` lists the `claude` process of a Terminal tab.
- Terminal accepts `do script` in an existing tab, and the text reaches the running program.

## Scenario Paths

**Happy path:**

> The user runs `ccl list` and sees two running sessions. They run `ccl close api`. The command types `/exit`, the process ends, the window closes, and the entry reads `exited`.

**First-run path:**

> No registry file exists. `ccl list` prints an empty list and exits 0. `ccl close` of any name exits 1 and says the name is unknown.

**Error / sad path:**

> A tty that runs another process refuses and types nothing. A session that ignores `/exit` gets `SIGTERM` after 15 seconds. A process that survives `SIGTERM` leaves the window open and the entry `running`, and the command exits 1.

**Cross-session continuity:**

> A closed entry keeps its session id. Step 7 resumes it, and step 8 snapshots and restores from it.

## Acceptance Criteria

- [ ] `ccl list --json` returns every registry entry with its reconciled status.
- [ ] When `/exit` succeeds, the close ends the process, closes the window, and marks the entry `exited`.
- [ ] When the session ignores `/exit`, the close sends `SIGTERM` after 15 seconds, then closes.
- [ ] When another process sits on the tty, the close refuses and types nothing.
- [ ] `ccl close --all` closes every session except the hub, and reports each result.
- [ ] A closed entry keeps its session id.
- [ ] Statement coverage is 80% or more.
