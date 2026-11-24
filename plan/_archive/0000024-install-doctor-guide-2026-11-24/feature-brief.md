---
title: "Feature Brief - Install, doctor, and user guide"
summary: "ccl install and uninstall, a full ccl doctor with ok, warn, and fail checks, and a user guide."
status: "approved"
version: "0.12.0"
---
# Feature Brief - Install, doctor, and user guide

**Feature ID:** 0000024-install-doctor-guide

## Business Goal

The human needs one command to set the tool up and one to remove it. They also need a health check that names each problem with its fix, and a guide that explains the security model and recovery.

## Features

| Feature | User Stories | Priority | Wave |
|---------|-------------|----------|------|
| Install | As a human, I want one command to place a signed binary, the hub folder, and the launch agent, so that setup takes one step. | must-have | 1 |
| Uninstall | As a human, I want one command to remove everything ccl added, so that nothing stays behind. | must-have | 1 |
| Doctor | As a human, I want each health check to report ok, warn, or fail with a fix, so that I know what to repair. | must-have | 1 |
| Terminal probes | As a human, I want the Automation grant tested from each context, so that a missing grant shows before a session fails. | must-have | 1 |
| User guide | As a human, I want a guide to the security model, the lid limit, and recovery, so that I know the limits of the tool. | must-have | 1 |

## Waves

One wave. The five features ship together.

## Target Architecture

### Components

| Component | Type | New or Existing | Responsibility |
|-----------|------|-----------------|---------------|
| install | component-pack | new | Copy and sign the binary, run install and uninstall, and probe the Terminal grant from each context. |
| cli | component-pack | existing | Register `install`, `uninstall`, and the hidden `probe` commands, and the doctor checks with three levels. |
| hub | component-pack | existing | Unchanged. `install` calls `hub.Install` and `hub.Agent`. |
| lifecycle | component-pack | existing | Gains the field `Dir` on `Cmd`. `install` uses `Runner` and `JobOpen`. |
| terminal | component-pack | existing | Unchanged. The probes use `Open`, `List`, and `Close`. |

### Data Ownership

| Data Store | Owner Component | Shared With |
|------------|----------------|-------------|
| The binary at `~/.local/bin/ccl` | install | none |
| `probe/` result files | install | none |
| The hub folder and the hub agent plist | hub | `install` calls the hub API and writes no file there. |
| `sessions.json`, `job.json`, `update.json`, `hub-health.json` | their owners | `uninstall` deletes the data folder as a whole and writes none of them. |

### Integration Points

| From | To | Method | Contract |
|------|-----|--------|----------|
| cli | install | Go package call | `install.Installer.Install`, `Uninstall`, and `Probes` |
| install | hub | Go package call | `hub.Install`, `hub.Agent.Install`, `hub.Agent.Remove` |
| install | codesign, launchctl | `lifecycle.Runner` | fixed program paths |
| cli | claude, brew, pmset, defaults | `lifecycle.Runner` | read-only commands |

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
- `ccl install` and `ccl uninstall`, with `--json`.
- Copy to `~/.local/bin/ccl`, then sign ad hoc or with the identity in `CCL_SIGN_ID`.
- The hub folder and the hub supervisor agent.
- The Automation prompt from a Terminal window, the hub's Bash tool, and a launchd job.
- `ccl doctor` checks: Claude Code version and cask, `claude auth status`, Remote Control availability, the three Automation probes, a sleep assertion, and the Terminal window-restore setting.
- `ok`, `warn`, and `fail` for each check, with a fix, in text and in `--json`.
- The user guide `docs/user-guide.md`.

### Out of Scope
- Homebrew packaging of `ccl` itself.
- A notarised build.
- A real-window run of the probes. The human runs `ccl doctor` at the MacBook after delivery.
- Sleep management. The human's own `caffeinate` keeps the Mac awake.

### Deferred
- The result of the three Terminal probes on a real Mac.

## Non-Functional Requirements

| NFR | Target | Measurement |
|-----|--------|-------------|
| Test coverage | 80% of statements or more | `go tool cover -func` total in CI |
| Dependencies | Zero third-party Go modules | `go.mod` holds no `require` line |
| Safety | The signing identity and every path reach a program as an argument and never as shell text | Test of the runner calls |
| Clean removal | An install then uninstall against a temporary HOME leaves no file | Test that walks the HOME |

## Constraints and Assumptions

### Constraints
- Standard library only (ADR-0000001).
- Each command file lives in `src/cli/` and registers from `init` (ADR-0000002).
- The hub allowlist keeps `install` and `uninstall` denied (ADR-0000013).

### Assumptions
- `~/.local/bin` is an acceptable fixed path, and the human may add it to `PATH`.
- `codesign` ships with macOS at `/usr/bin/codesign`.
- A launchd job and a Terminal window can each trigger their own Automation prompt.

## Scenario Paths

**Happy path:**

> The human runs `ccl install`. The binary lands at `~/.local/bin/ccl` with a signature. The hub folder and the agent exist. Three probes run and each prints `ok`.

**First-run path:**

> No `~/.local/bin` and no data folder exist. Install creates both with private modes. A first Terminal probe raises the Automation prompt, and the human allows it.

**Error / sad path:**

> The human denied the Automation grant. The Terminal probe prints `fail` with the fix: allow ccl under System Settings, Privacy and Security, Automation. Install still completes and exits 0 with that line shown.

**Cross-session continuity:**

> An update job is open. `ccl uninstall` refuses and names the open job. After the job ends, uninstall removes the agent, the binary, and the data folder.

## Acceptance Criteria

- [ ] An install then uninstall against a temporary HOME leaves no file.
- [ ] Each `ccl doctor --json` check reports `ok`, `warn`, or `fail`, and a fix when it is not `ok`.
- [ ] `CCL_SIGN_ID` selects the signing identity. An unset value signs ad hoc.
- [ ] The three Terminal probes each report `ok` or `fail` with a fix.
- [ ] `docs/user-guide.md` covers the Remote Control security model, the lid-closed-on-battery limit, and recovery.
- [ ] Statement coverage is 80% or more.
