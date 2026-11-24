---
title: "Feature Brief - Open a session with Remote Control"
summary: "A sessions component and ccl open, which start Claude Code in a visible window with Remote Control on and record the session."
status: "approved"
version: "0.6.0"
---
# Feature Brief - Open a session with Remote Control

**Feature ID:** 0000010-open-session

## Business Goal

The human wants to start a Claude Code session in a local repo, in a visible window, with Remote Control already on. They then drive it from the Claude phone app. Later steps list, close, snapshot, and supervise sessions, so each opened session must land in the registry.

## Features

| Feature | User Stories | Priority | Wave |
|---------|-------------|----------|------|
| Open a session | As a phone user, I run `ccl open {repo}`, so that a visible window runs Claude Code with Remote Control on. | must-have | 1 |
| Session names | As an operator, I open two sessions in one repo, so that each gets its own name. | must-have | 1 |
| Registry record | As an operator, I open a session, so that `sessions.json` records it for later commands. | must-have | 1 |

## Waves

One wave. The three features ship together.

## Target Architecture

### Components

| Component | Type | New or Existing | Responsibility |
|-----------|------|-----------------|---------------|
| sessions | component-pack | new | Check the repo folder, pick a name, open the window, and record the session. |
| cli | component-pack | existing | Register `ccl open`, resolve the repo argument, and print the result. |
| terminal | component-pack | existing | Open the window. Unchanged. |
| registry | component-pack | existing | Record the session. Unchanged. |
| repos | component-pack | existing | Resolve a short name. Unchanged. |

### Data Ownership

| Data Store | Owner Component | Shared With |
|------------|----------------|-------------|
| `sessions.json` | registry | none. `sessions` writes through the registry API. |

### Integration Points

| From | To | Method | Contract |
|------|-----|--------|----------|
| cli | repos | Go package call | `repos.Load`, `repos.List`, and `repos.Resolve` |
| cli | sessions | Go package call | `sessions.Opener.Open` |
| sessions | terminal | Go interface call | `Terminal.Open` and `Terminal.Close` |
| sessions | registry | Go package call | `Registry.List` and `Registry.Add` |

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
- The `sessions` component with its manifest and docs.
- `ccl open {repo} [--name {n}]` with `--json`.
- A repo argument that is a short name or a path.
- The command `claude --session-id {uuid} --name {n} --remote-control {n}` in the repo folder.
- A check that the folder exists and holds `.git`.
- A default name from the repo folder, with a `-2`, `-3` suffix when a registry entry holds the name.
- A report that the session awaits folder trust.

### Out of Scope
- Listing and closing sessions (step 6).
- Resolving a short name in `ccl resume` (backlog entry 0000027).
- A check that claude stays up after the window opens.
- Reading the folder-trust state.
- Setting the hub flag (step 10).

### Deferred
- None.

## Non-Functional Requirements

| NFR | Target | Measurement |
|-----|--------|-------------|
| Test coverage | 80% of statements or more | `go tool cover -func` total in CI |
| Dependencies | Zero third-party Go modules | `go.mod` holds no `require` line |
| Safety | `ccl open` never opens a folder without `.git` | Test `TestReq001NoGitFolder` fails if it does |

## Constraints and Assumptions

### Constraints
- Standard library only (ADR-0000001).
- The command file lives in `src/cli/` and registers from `init` (ADR-0000002).
- `sessions` imports `terminal` and `registry`, and never the reverse.

### Assumptions
- Claude Code starts with `--session-id`, `--name`, and `--remote-control` together.
- The user has a claude.ai login. The human verifies the real-window check.

## Scenario Paths

**Happy path:**

> The user runs `ccl open catalogue`. A Terminal window opens in the repo and runs Claude Code with Remote Control. The command prints the name, session id, and window id.

**First-run path:**

> No registry file exists. The registry creates it with the first entry.

**Error / sad path:**

> A name that matches no repo, an ambiguous name, a path with no `.git`, or a taken `--name` exits non-zero before any window opens. If the registry write fails, the command closes the window.

**Cross-session continuity:**

> The registry entry holds the repo path and session id. Step 6 lists and closes the session, and step 7 resumes it.

## Acceptance Criteria

- [ ] With fakes, `ccl open {repo} --json` returns the name, session id, and window id.
- [ ] The launcher script holds the exact `claude` argv.
- [ ] The registry holds a `running` entry for the session.
- [ ] A second session in the same repo gets the suffix `-2`.
- [ ] A folder with no `.git` fails before a window opens.
- [ ] The output says the session awaits folder trust.
- [ ] Statement coverage is 80% or more.
