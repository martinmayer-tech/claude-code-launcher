---
title: "Feature Brief - Session registry"
summary: "A durable, crash-safe record of every session ccl opened, with reconciliation against live windows."
status: "approved"
version: "0.2.0"
---
# Feature Brief - Session registry

**Feature ID:** 0000006-session-registry

## Business Goal

`ccl` needs a durable record of each session it opened. The record survives manual window closes, Terminal crashes, and reboots. Steps 5 to 12 of initiative 0000001 read and write sessions only through this registry.

## Features

| Feature | User Stories | Priority | Wave |
|---------|-------------|----------|------|
| Durable store | As the `ccl` program, I save every session entry to `sessions.json`, so that a crash or reboot loses nothing. | must-have | 1 |
| Safe writes | As the `ccl` program, I write through a temp file and a lock, so that a crash leaves the old file intact and two writers never lose an entry. | must-have | 1 |
| Reconciliation | As an operator, I see each session's true status after every command, so that a closed window shows `window-lost` and an ended process shows `exited`. | must-have | 1 |
| Registry API | As a step author, I call one Go API, so that no other component touches the file. | must-have | 1 |

## Waves

One wave. The four features ship together.

## Target Architecture

### Components

| Component | Type | New or Existing | Responsibility |
|-----------|------|-----------------|---------------|
| registry | component-pack | new | Own `sessions.json`. Load, save, add, update, remove, and reconcile session entries. |

### Data Ownership

| Data Store | Owner Component | Shared With |
|------------|----------------|-------------|
| `~/Library/Application Support/ccl/sessions.json` | registry | none. Other components write only through the registry API. |

### Integration Points

| From | To | Method | Contract |
|------|-----|--------|----------|
| registry | Terminal windows | An injected `WindowLister` interface that step 2's adapter will satisfy | Go interface |
| registry | process table | An injected `ProcessLister` interface that runs `ps -t {tty}` in production | Go interface |

## Stack

| Concern | Decision |
|---------|----------|
| Language | Go, with the standard library only |
| Runtime | Go binary on macOS |
| Framework | none |
| Frontend | none |
| Database | none. A JSON file holds the data. |
| ORM | none |
| Testing | `testing` from the standard library |
| IaC | none |
| Cloud | none |
| Compute | none |
| CI | GitHub Actions on `macos-latest` |
| Build target | local |

## Scope Boundaries

### In Scope
- A `registry` component that owns `~/Library/Application Support/ccl/sessions.json`.
- Folder mode `0700` and file mode `0600`.
- An entry with name, repo path, session id, window id, tty, status, a hub flag, and timestamps.
- A schema version in the file.
- Writes through a temp file opened with `O_EXCL` and mode `0600`, then `fsync` and `rename`, under an `flock` lock.
- Reconciliation against live windows (title and tty) and `ps -t {tty}`.
- The statuses `running`, `window-lost`, `exited`, and `unknown`.

### Out of Scope
- Any `ccl` command that opens, lists, or closes a session. Later steps add them.
- The real Terminal adapter. Step 2 builds it, and this step uses an injected interface.
- Setting the hub flag from a command. Step 10 does that.

### Deferred
Nothing deferred.

## Non-Functional Requirements

| NFR | Target | Measurement |
|-----|--------|-------------|
| Test coverage | 80% of statements or more | `go tool cover -func` total in CI |
| Dependencies | Zero third-party Go modules | `go.mod` holds no `require` line |
| File permissions | Folder `0700`, file `0600` | A test reads the modes with `os.Stat` |

## Constraints and Assumptions

### Constraints
- Standard library only (ADR-0000001).
- Other components never write the file. They use the registry API.

### Assumptions
- `syscall.Flock` works on the macOS runner.
- A `tty` value such as `/dev/ttys003` identifies a Terminal tab.

## Scenario Paths

**Happy path:**

> A caller adds an entry. The registry writes it through the temp file and returns. The next load returns the same entry.

**First-run path:**

> The folder and the file do not exist. The first load returns an empty registry. The first save creates the folder at `0700` and the file at `0600`.

**Error / sad path:**

> The process stops between the temp write and the rename. The old `sessions.json` is intact and the next load reads it. A file with an unknown schema version fails with a clear error and is never overwritten.

**Cross-session continuity:**

> After a reboot, every window is gone. Reconciliation marks each entry that has no live window and no live process, so the registry shows what ended.

## Acceptance Criteria

- [ ] A crash mid-write leaves the old file intact.
- [ ] Two concurrent writers never lose an entry.
- [ ] The folder mode is `0700` and the file mode is `0600`.
- [ ] Reconciliation sets `running`, `window-lost`, `exited`, or `unknown` from live windows and `ps -t {tty}`.
- [ ] A file with an unknown schema version fails and stays unchanged.
- [ ] Statement coverage is 80% or more, and `go.mod` holds no third-party module.
