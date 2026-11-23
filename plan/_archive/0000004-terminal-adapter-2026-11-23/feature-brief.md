---
title: "Feature Brief - Terminal adapter"
summary: "A terminal component that opens and closes visible Terminal.app windows through fixed AppleScript files and a private launcher script."
status: "approved"
version: "0.3.0"
---
# Feature Brief - Terminal adapter

**Feature ID:** 0000004-terminal-adapter

## Business Goal

`ccl` must open and close visible Terminal.app windows that run Claude Code. Building AppleScript from user text would allow injection. This step adds one component that takes values only through `argv` and runs only a private launcher script.

## Features

| Feature | User Stories | Priority | Wave |
|---------|-------------|----------|------|
| Terminal interface and fake | As a step author, I call a Go interface, so that my tests open no real window. | must-have | 1 |
| Launcher script | As an operator, I name a repo with quotes or `$()`, so that the name reaches `claude` as one argument. | must-have | 1 |
| AppleScript adapter | As a maintainer, I rely on one fixed script per operation, so that no user text enters AppleScript source. | must-have | 1 |
| Timeouts and error mapping | As an operator, I see a clear permission error, so that I know to grant Automation access. | must-have | 1 |
| Contract suite | As a maintainer, I run one suite against the fake and the real Terminal, so that both behave alike. | must-have | 1 |

## Waves

One wave. The five features ship together.

## Target Architecture

### Components

| Component | Type | New or Existing | Responsibility |
|-----------|------|-----------------|---------------|
| terminal | component-pack | new | Open and close Terminal windows, write launcher scripts, and offer a fake for tests. |

### Data Ownership

| Data Store | Owner Component | Shared With |
|------------|----------------|-------------|
| Launcher script files | terminal | none |

### Integration Points

| From | To | Method | Contract |
|------|-----|--------|----------|
| terminal | Terminal.app | `/usr/bin/osascript {file} {args...}` through `exec.Command` | `src/terminal/docs/interface-contract.md` |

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
- A `terminal` package with a `Terminal` interface, an AppleScript adapter, and a fake.
- Two fixed AppleScript files, one to open a window and one to close it.
- A `0700` launcher script that runs `exec claude ...` with each argument quoted.
- A window title of `ccl:{name}:{uuid}`, and a result that holds the window id and the tab tty.
- A timeout on every call, and a permission error for AppleScript error -1743.
- One contract suite that runs against the fake always and against real Terminal when `CCL_E2E=1`.

### Out of Scope
- Any `ccl` command. Step 5 adds `ccl open`.
- Session state. Step 3 adds the registry.
- Terminal emulators other than Terminal.app.

### Deferred
- The real-window contract run needs an Automation grant. The human records its result. It is not part of CI.

## Non-Functional Requirements

| NFR | Target | Measurement |
|-----|--------|-------------|
| Test coverage | 80% of statements or more | `go tool cover -func` total in CI |
| Dependencies | Zero third-party Go modules | `go.mod` holds no `require` line |
| Call time | Every call ends within its timeout, 15 seconds by default | A test with a runner that never returns |

## Constraints and Assumptions

### Constraints
- A real-window test needs a Terminal Automation grant. It runs only when `CCL_E2E=1` and the human records it (chart decision).
- No unit test calls `osascript` or `claude` (Go notes).

### Assumptions
- `/usr/bin/osascript` exists on macOS.
- Terminal reports the window id and the tab tty through AppleScript.

## Scenario Paths

**Happy path:**

> The caller opens a window for repo `api`. The adapter writes a `0700` launcher, runs the open script with the launcher path and the title, and returns the window id and tty. Closing the window runs the close script with that id.

**First-run path:**

> The launcher folder does not exist. The adapter creates it with mode `0700` and writes the AppleScript files into it.

**Error / sad path:**

> The adapter rejects a name with control characters before it writes any file. A call that outlives its timeout returns a timeout error. Error -1743 returns a permission error that names the Automation setting. A missing window returns a not-found error.

**Cross-session continuity:**

> The adapter keeps no state. An interrupted open can leave a launcher file. The file holds no secret, and the caller closes or removes it later.

## Acceptance Criteria

- [ ] The contract suite passes against the fake in CI.
- [ ] A repo name holding quotes, spaces, `$()`, and backticks reaches the launcher script as one argument and never enters AppleScript source.
- [ ] The launcher file has mode `0700`, and Terminal runs only that path.
- [ ] Each call has a timeout, and error -1743 maps to a permission error.
- [ ] The window title reads `ccl:{name}:{uuid}`, and Open returns the window id and tty.
- [ ] Statement coverage is 80% or more, and `go.mod` holds no third-party module.
