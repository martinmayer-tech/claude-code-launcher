---
title: "Feature Brief - Update and restart as a launchd job"
summary: "ccl update and ccl restart return a job id at once. A one-shot launchd job closes every session, upgrades Claude Code, and reopens each session."
status: "approved"
version: "0.10.0"
---
# Feature Brief - Update and restart as a launchd job

**Feature ID:** 0000018-update-restart

## Business Goal

A Claude Code upgrade needs every session closed, and the hub session runs the command. If the hub closes its own window, the upgrade stops half way. A launchd job outlives the hub. It closes every session, upgrades Claude Code with Homebrew, and reopens every session with the hub last.

## Features

| Feature | User Stories | Priority | Wave |
|---------|-------------|----------|------|
| Update status file | As an operator, I need a status file with both versions and the outcome, so that I can see what the update did. | must-have | 1 |
| Update and restart job | As an operator, I need a job that closes all sessions, upgrades, and reopens them even when the upgrade fails, so that I never lose a session. | must-have | 1 |
| Hub last | As an operator, I need the job to close and reopen the hub too, and to reopen it last, so that the caller comes back after its peers. | must-have | 1 |
| Launchd launch | As an operator, I need `ccl update` and `ccl restart` to return a job id at once, so that the caller can exit before the job closes its window. | must-have | 1 |

## Waves

One wave. The four features ship together.

## Target Architecture

### Components

| Component | Type | New or Existing | Responsibility |
|-----------|------|-----------------|---------------|
| lifecycle | component-pack | existing | Run the update steps, write the status file, and write and start the launchd job. |
| cli | component-pack | existing | Register `ccl update`, `ccl restart`, and the hidden job entry point. |
| registry | component-pack | existing | Unchanged. The job reads entries through it. |
| sessions | component-pack | existing | Unchanged. The job closes sessions through it. |
| resume | component-pack | existing | Unchanged. The job reopens sessions through it. |

### Data Ownership

| Data Store | Owner Component | Shared With |
|------------|----------------|-------------|
| `job.json` and `job.lock` | lifecycle | none |
| `update.json` | lifecycle | none |
| Job plists and logs | lifecycle | none |
| `sessions.json` | registry | none. `lifecycle` reads it through the registry API. |

### Integration Points

| From | To | Method | Contract |
|------|-----|--------|----------|
| cli | lifecycle | Go package call | `lifecycle.Launcher.Start` and `lifecycle.Updater.Run` |
| lifecycle | launchd | `launchctl bootstrap gui/{uid}` | A plist file with absolute paths |
| lifecycle | Homebrew | `brew list --cask` and `brew upgrade --cask` | Process with a 10-minute timeout |
| lifecycle | claude | `claude --version` | Process |
| lifecycle | sessions, resume, registry | Go interface calls | `Close`, `Resume`, `Reconcile` |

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
- `ccl update` and `ccl restart`. Each prints a job id and exits.
- A one-shot launchd job that starts through `launchctl bootstrap gui/{uid}`. Its plist uses absolute paths, sets `PATH` and `HOME`, and its log folder exists before the start.
- A cask lookup with `brew list --cask`. It tries `claude-code@latest`, then `claude-code`.
- `brew upgrade --cask {cask}` with `HOMEBREW_NO_AUTO_UPDATE=1` and a 10-minute timeout that stops the process group.
- `claude --version` before and after the upgrade.
- A job that reopens every session when the upgrade fails, times out, or finds no cask. It reopens the hub last.
- The status file `update.json`, with no secrets and no Remote Control URLs.

### Out of Scope
- The hub session and its supervisor. Steps 10 and 11 own them.
- A command that reads the status file. The doctor in step 12 may read it.
- A retry of a failed upgrade.
- Any change to how `close` or `resume` work.

### Deferred
- None.

## Non-Functional Requirements

| NFR | Target | Measurement |
|-----|--------|-------------|
| Test coverage | 80% of statements or more | `go tool cover -func` total in CI |
| Dependencies | Zero third-party Go modules | `go.mod` holds no `require` line |
| Return time | `ccl update` returns without waiting for the job | A test with a fake `launchctl` |
| Test speed | No test waits on a real timer except one process group test of under 2 seconds | Injected clocks and fakes |

## Constraints and Assumptions

### Constraints
- Standard library only (ADR-0000001).
- Each command registers from `init` in `src/cli/` (ADR-0000002).
- `lifecycle` writes `sessions.json` through no path.
- The status file holds no token and no Remote Control URL.

### Assumptions
- `launchctl bootstrap gui/{uid}` works from a Terminal session of the logged-in user.
- Homebrew sits at `/opt/homebrew/bin/brew` or `/usr/local/bin/brew`.
- `claude --version` prints the version on its first line.

## Scenario Paths

**Happy path:**

> The hub runs `ccl update`. It prints a job id and exits. The job closes every session including the hub, upgrades the cask, and reopens each session with the hub last. `update.json` holds both versions and the outcome `upgraded`.

**First-run path:**

> No sessions run and no job file exists. `ccl restart` starts a job with no sessions. The status file reads `done` with the outcome `restarted`.

**Error / sad path:**

> The upgrade fails or times out. The job still reopens every session. The outcome reads `failed` or `timeout`. If the host has no cask, the outcome reads `not-installed` and the job reopens the sessions without an upgrade.

**Cross-session continuity:**

> The job stops after the close. The next `ccl restore` finishes the open job and reopens each session once. The hub still reopens last.

## Acceptance Criteria

- [ ] With fakes, an upgrade that succeeds, fails, or times out reopens every session and writes both versions and the outcome to `update.json`.
- [ ] The job closes the hub and reopens it after every other session.
- [ ] A host with neither cask reports `not-installed` and reopens the sessions without an upgrade.
- [ ] `ccl update` and `ccl restart` return a job id after `launchctl bootstrap` and wait for nothing else.
- [ ] The plist passes `plutil -lint`, uses absolute paths, and sets `PATH` and `HOME`.
- [ ] The status file holds no Remote Control URL and no secret, and has mode `0600`.
- [ ] Statement coverage is 80% or more.
