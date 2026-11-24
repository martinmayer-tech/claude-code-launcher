---
title: "Feature Brief - Hub session"
summary: "A hub component and ccl hub start, which open one coordinating Claude Code session with a fixed allowlist."
status: "approved"
version: "0.6.0"
---
# Feature Brief - Hub session

**Feature ID:** 0000020-hub-session

## Business Goal

The human drives `ccl` from the phone through one Claude Code session that coordinates the others. That session must act only through a short list of `ccl` subcommands. It must also ignore instructions that arrive in tool output.

## Features

| Feature | User Stories | Priority | Wave |
|---------|-------------|----------|------|
| Hub folder | As a phone user, I start the hub, so that it runs from a folder with trust rules, a `ccl` skill, and an allowlist. | must-have | 1 |
| Hub start | As a phone user, I run `ccl hub start`, so that one hub session opens with Remote Control named Launcher. | must-have | 1 |
| One hub | As an operator, I run `ccl hub start` twice, so that the second call opens no second hub. | must-have | 1 |
| Hub resume | As a phone user, I restart the hub, so that it resumes its own session. | should-have | 1 |

## Waves

One wave. The four features ship together.

## Target Architecture

### Components

| Component | Type | New or Existing | Responsibility |
|-----------|------|-----------------|---------------|
| hub | component-pack | new | Own the hub folder. Open, resume, and record the hub session. |
| cli | component-pack | existing | Register `ccl hub start` and print the result. |
| terminal | component-pack | existing | Open the window. Unchanged. |
| registry | component-pack | existing | Record the entry with the `hub` flag. Unchanged. |

### Data Ownership

| Data Store | Owner Component | Shared With |
|------------|----------------|-------------|
| `sessions.json` | registry | none. `hub` writes through the registry API. |
| Hub folder `CLAUDE.md`, skill, and `settings.json` | hub | none |
| `update-status.json` | lifecycle (step 9) | `hub` reads it and never writes it. |

### Integration Points

| From | To | Method | Contract |
|------|-----|--------|----------|
| cli | hub | Go package call | `hub.Starter.Start` |
| hub | terminal | Go interface call | `Terminal.Open` and `Terminal.Close` |
| hub | registry | Go package call | `Registry.List`, `Add`, and `Update` |
| hub | process table | Go interface call | `OnTTY`, which `resume.NewProcesses` satisfies |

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
- The `hub` component with its manifest and docs.
- The hub folder: `CLAUDE.md` with trust rules, a `ccl` skill, and `.claude/settings.json`.
- An allowlist for list, open, resume, close, and repos. `update`, `restart`, and `close --all` ask. `install` and `uninstall` stay denied.
- `ccl hub start` with `--json`.
- The command `claude --remote-control Launcher`, with `--session-id` for a new hub and `--resume` for an existing one.
- A registry entry named `hub` with the `hub` flag.
- A read of the update status file at start.

### Out of Scope
- Restarting a failed hub. Step 11 owns the supervisor.
- Writing the update status file. Step 9 owns it.
- The `list` and `close` commands. Step 6 owns them.
- Installing the hub folder at install time. Step 12 owns it.

### Deferred
- None.

## Non-Functional Requirements

| NFR | Target | Measurement |
|-----|--------|-------------|
| Test coverage | 80% of statements or more | `go tool cover -func` total in CI |
| Dependencies | Zero third-party Go modules | `go.mod` holds no `require` line |
| Safety | The allowlist grants no command beyond the five named | Test `TestReq001AllowlistExact` fails if it does |

## Constraints and Assumptions

### Constraints
- Standard library only (ADR-0000001).
- The command file lives in `src/cli/` and registers from `init` (ADR-0000002).
- `hub` imports `terminal` and `registry`, and never the reverse.

### Assumptions
- Claude Code accepts `--remote-control` with a name that differs from `--name`.
- Claude Code reads `.claude/settings.json` and `.claude/skills/` from its working folder.
- The user has a claude.ai login. The human verifies the real-window check.

## Scenario Paths

**Happy path:**

> The user runs `ccl hub start`. A window opens in the hub folder and runs Claude Code with Remote Control named Launcher. The command prints the session id and window id.

**First-run path:**

> No hub folder and no registry file exist. The command writes the folder files and the first entry.

**Error / sad path:**

> A registry entry named `hub` without the hub flag, or an unwritable hub folder, exits 1 before any window opens. If the registry write fails, the command closes the window.

**Cross-session continuity:**

> The registry entry holds the hub session id. After a restart, `ccl hub start` resumes that session. If the hub still runs, the command opens no window.

## Acceptance Criteria

- [ ] The allowlist in `.claude/settings.json` lists exactly list, open, resume, close, and repos.
- [ ] `update`, `restart`, and `close --all` ask. `install` and `uninstall` stay denied.
- [ ] `ccl hub start` with fakes opens one entry flagged `hub`.
- [ ] A second call opens no second hub.
- [ ] A hub entry with a session id resumes that session.
- [ ] The command prints the update status when the file exists.
- [ ] Statement coverage is 80% or more.
