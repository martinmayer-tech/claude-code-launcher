---
title: "Initiative: 0000001 - Initial build"
summary: "Builds ccl, a Go CLI that opens, closes, resumes, and updates visible Claude Code sessions with Remote Control, driven from a hub session."
status: "delivered"
---
# Initiative: 0000001 - Initial build

**Goal:** Build `ccl`, a macOS command-line tool in Go. It opens visible Terminal windows that run Claude Code with Remote Control on, so the human can drive them from the Claude phone app. It closes and resumes those sessions and updates Claude Code through Homebrew. A hub session coordinates every other session.

**Branch:** initiative/0000001-initial-build

**Status:** delivered

**Position:** 13

**Speed:** standard

**Step CI fixes:** allowed

**Concurrency:** 4

## Stop conditions

- A step prints a `Blocked:` line.
- A step's CI fails twice after its own fix attempt.
- A step meets a fork that no `## Decisions` row covers.

## Schema changes

**Unpredicted additive changes:** pre-approved

| Step | Component | Change | Kind |
|------|-----------|--------|------|
| 1 | none | none | none |
| 2 | none | none | none |
| 3 | registry | New `sessions.json` with a schema version | additive |
| 4 | repos | New repo config with roots and aliases | additive |
| 5 | none | none | none |
| 6 | none | none | none |
| 7 | none | none | none |
| 8 | lifecycle | New job state file | additive |
| 9 | lifecycle | New update status file | additive |
| 10 | registry | Hub flag on a registry entry | additive |
| 11 | none | none | none |
| 12 | none | none | none |

## Dependencies

| Step | Name | Kind | Purpose |
|------|------|------|---------|
| 1 | golangci-lint, gofumpt, govulncheck | library | Dev tools only, for lint, format, and vulnerability checks. No runtime library. |
| 2 | none | none | none |
| 3 | none | none | none |
| 4 | none | none | none |
| 5 | none | none | none |
| 6 | none | none | none |
| 7 | none | none | none |
| 8 | none | none | none |
| 9 | none | none | none |
| 10 | none | none | none |
| 11 | none | none | none |
| 12 | none | none | none |

## Decisions

| Step | Fork | Pre-approved answer | Bump effect |
|------|------|---------------------|-------------|
| 1 | The testing standard asks for a 70% branch coverage gate | Gate on 80% statement coverage. Go reports no branch coverage. | none |
| 1 | The CI runner's Go version differs from the local one | Pin the version in `go.mod` and install that version with `setup-go` | none |
| 1-12 | Two steps conflict on the same file | Keep both changes | none |
| 2, 5 | A real-window test needs a Terminal Automation grant | Skip it unless `CCL_E2E=1`, and record it as human-verified | none |
| 5 | The folder-trust state can't be read | Open the session and report that it awaits trust | none |
| 7 | `--resume` with `--remote-control` doesn't turn on Remote Control | Use `--settings '{"remoteControlAtStartup":true}'`. If that also fails, stop with `Blocked:`. | none |
| 7 | The transcript format has drifted | Skip unknown records and keep the rest | none |
| 9 | Neither `claude-code@latest` nor `claude-code` is installed | Report it and reopen the sessions without upgrading | none |
| 9 | launchd needs a GUI session that CI lacks | Test the plist with `plutil` and use a fake `launchctl` | none |
| 12 | The Terminal permission test has no recorded result | Don't wait for the test. `ccl install` triggers the Automation prompt from each context. `ccl doctor` probes Terminal from a Terminal window, the hub's Bash tool, and a launchd job. It reports `ok` or `fail` for each, with a fix. The human runs `ccl doctor` at the MacBook after delivery. Result: not needed before the step | none |

## Baselines

| Step | Target | Baseline | Source |
|------|--------|----------|--------|
| 1 | none | none | none |
| 2 | none | none | none |
| 3 | none | none | none |
| 4 | none | none | none |
| 5 | none | none | none |
| 6 | none | none | none |
| 7 | none | none | none |
| 8 | none | none | none |
| 9 | none | none | none |
| 10 | none | none | none |
| 11 | none | none | none |
| 12 | none | none | none |

## Criteria

| Step | Criterion | Noise and margin | Checked in |
|------|-----------|------------------|------------|
| 1 | Every CI gate passes, with statement coverage at 80% or more | Coverage is deterministic for the same code | CI |
| 2 | The terminal contract suite passes against the fake | Deterministic, with no real windows | CI |
| 2 | The terminal contract suite passes against real Terminal | Needs the Automation grant | local |
| 3 | Concurrent writers never lose a registry entry | Deterministic with an injected lock | CI |
| 4 | An ambiguous prefix fails and names the candidates | Deterministic | CI |
| 5 | `ccl open` writes the exact `claude` argv to the launcher script | Deterministic with fakes | CI |
| 5 | A real `ccl open` shows a visible window with Remote Control on | Needs the Automation grant and a claude.ai login | local |
| 6 | The close timeline tests pass with an injected clock | No real timers | CI |
| 7 | The transcript fixture tests pass, and the parser never panics | Deterministic | CI |
| 8 | A job stopped after any phase reopens each session exactly once | Deterministic with fault injection | CI |
| 9 | Success, failure, and timeout of the upgrade all reopen every session | Deterministic with fakes | CI |
| 10 | The hub allowlist lists exactly the named subcommands | Deterministic | CI |
| 11 | A fourth hub failure within 10 minutes opens nothing | Deterministic with an injected clock | CI |
| 12 | Install then uninstall against a temporary HOME leaves no files | Deterministic | CI |

## P1 skips

| Step | Skip P1 | Reason |
|------|---------|--------|
| 1 | no | The step changes code. |
| 2 | no | The step changes code. |
| 3 | no | The step changes code. |
| 4 | no | The step changes code. |
| 5 | no | The step changes code. |
| 6 | no | The step changes code. |
| 7 | no | The step changes code. |
| 8 | no | The step changes code. |
| 9 | no | The step changes code. |
| 10 | no | The step changes code. |
| 11 | no | The step changes code. |
| 12 | no | The step changes code. |

## Steps

| Step | Feature id | Title | Backlog entries | Bump | Version | Status | Lane | After |
|------|------------|-------|-----------------|------|---------|--------|------|-------|
| 1 | 0000002-scaffold-and-gates | Scaffold and quality gates | 0000003 | minor | 0.1.0 | merged | core | |
| 2 | 0000004-terminal-adapter | Terminal adapter | 0000005 | minor | 0.3.0 | merged | terminal | 1 |
| 3 | 0000006-session-registry | Session registry | 0000007 | minor | 0.2.0 | merged | registry | 1 |
| 4 | 0000008-repo-catalogue | Repo catalogue | 0000009 | minor | 0.5.0 | merged | repos | 1 |
| 5 | 0000010-open-session | Open a session with Remote Control | 0000011 | minor | 0.6.0 | merged | sessions | 2-4 |
| 6 | 0000012-list-close-sessions | List and close sessions | 0000013 | minor | 0.7.0 | merged | sessions | 5 |
| 7 | 0000014-resume-session | Resume a past session | 0000015 | minor | 0.4.0 | merged | resume | 2, 3 |
| 8 | 0000016-snapshot-restore | Snapshot, close all, and restore | 0000017 | minor | 0.8.0 | merged | lifecycle | 6, 7 |
| 9 | 0000018-update-restart | Update and restart as a launchd job | 0000019 | minor | 0.10.0 | merged | lifecycle | 8 |
| 10 | 0000020-hub-session | Hub session | 0000021 | minor | 0.9.0 | merged | hub | 5 |
| 11 | 0000022-hub-supervisor | Hub supervisor | 0000023 | minor | 0.11.0 | merged | hub | 9, 10 |
| 12 | 0000024-install-doctor-guide | Install, doctor, and user guide | 0000025 | minor | 0.12.0 | merged | core | 11 |

## Merges

The merge queue adds one row for each step it merges. See the merge queue section of the roadmap standards.

| Step | PR | Merge commit | Version | Merged at |
|------|----|--------------|---------|-----------|
| 1 | #2 | tag v0.1.0 | 0.1.0 | 2026-11-23T01:33:03Z |
| 3 | #3 | tag v0.2.0 | 0.2.0 | 2026-11-23T01:44:33Z |
| 2 | #4 | tag v0.3.0 | 0.3.0 | 2026-11-23T01:53:35Z |
| 7 | #5 | tag v0.4.0 | 0.4.0 | 2026-11-23T02:09:53Z |
| 4 | #6 | tag v0.5.0 | 0.5.0 | 2026-11-24T00:30:18Z |
| 5 | #7 | tag v0.6.0 | 0.6.0 | 2026-11-24T01:03:47Z |
| 6 | #8 | tag v0.7.0 | 0.7.0 | 2026-11-24T01:46:41Z |
| 8 | #10 | tag v0.8.0 | 0.8.0 | 2026-11-24T02:43:38Z |
| 10 | #9 | tag v0.9.0 | 0.9.0 | 2026-11-24T02:46:28Z |
| 9 | #11 | tag v0.10.0 | 0.10.0 | 2026-11-24T03:24:22Z |
| 11 | #12 | tag v0.11.0 | 0.11.0 | 2026-11-24T04:02:03Z |
| 12 | #14 | tag v0.12.0 | 0.12.0 | 2026-11-24T10:02:36Z |
