# Architecture Overview

> Living document. Reflects current system state. Updated after every pipeline run.
> Do not archive this file. Update it in place.

Last updated: 0000055-tui-animated-characters

## System Summary

`ccl` is a macOS command-line tool written in Go. It opens, lists, closes, snapshots, restores, and resumes visible Claude Code sessions. It also updates Claude Code. Today it holds these parts:

- The entry point, the command registry, and the doctor skeleton.
- The session registry and the terminal adapter.
- The resume component, the repo catalogue, and the session opener.
- The session list and the checked close.
- The snapshot job that closes every session and reopens each one once.
- The update and restart job that runs in launchd, upgrades Claude Code, and reopens the hub last.
- The projects component, which adds, lists, and removes the folders that `ccl` opens, and stores the Remote Control setting of each and the motion setting.
- The hub component, which starts the session that coordinates the others and reopens it when it goes missing.
- The tui component, which shows the projects and sessions in one terminal screen and opens, resumes, and closes sessions. Animated characters show each state.

## Components

| Component | Type | Purpose | Status |
|-----------|------|---------|--------|
| cli | component-pack | The `ccl` entry point, command registry, output helpers, and doctor check registry | active |
| projects | component-pack | The trust check against `~/.claude.json`, the project folders, and their Remote Control setting | active |
| registry | component-pack | The owner of `sessions.json`, with safe writes and reconciliation | active |
| terminal | component-pack | Opens, lists, and closes Terminal windows, types one line, writes launcher scripts, and offers a fake | active |
| resume | component-pack | Reads transcripts, lists past sessions, and reopens one | active |
| sessions | component-pack | Opens a session in a window, with Remote Control only on request, records it, and closes sessions with a checked timeline | active |
| lifecycle | component-pack | Owns the job file, lock, and update status file. Closes and reopens the sessions exactly once, and runs the update and restart as a launchd job | active |
| hub | component-pack | Writes the hub folder, opens or resumes the hub session, records it with the hub flag, and supervises it with a launch agent | active |
| tui | component-pack | The terminal screen that lists projects and sessions and calls a backend to open, resume, and close them | active |
| install | component-pack | Copies and signs the binary at a fixed path, sets up and removes the hub folder and agent, and probes the Terminal Automation grant | active |

## Communication Patterns

```mermaid
flowchart LR
    M[main] -->|Run| R[command registry]
    R -->|dispatch| C[command files]
    C -->|RegisterCheck| D[doctor checks]
    C -->|API| S[session registry]
    S -->|flock and rename| F[sessions.json]
    T[Terminal interface] --> A[AppleScript adapter]
    T --> TF[fake]
    A -->|osascript file argv| W[Terminal.app]
    A -->|writes| L[launcher script]
    C -->|resume| Q[resume logic]
    Q --> T
    Q --> S
    Q -->|reads| J[(transcripts)]
    C -->|ccl open| N[sessions]
    N --> T
    N --> S
    C -->|ccl list| S
    C -->|ccl close| N
    C -->|ccl snapshot, ccl restore| B[lifecycle]
    B -->|Close| N
    B -->|Resume| Q
    B -->|writes| K[job.json, job.lock, update.json]
    C -->|ccl update, ccl restart| B
    B -->|bootstrap| LD[launchctl]
    LD -->|runs ccl job-run| C
    B -->|upgrade| BR[brew]
    N -->|ps, SIGTERM| O[processes on the tty]
    C -->|ccl hub start, ensure, agent| H[hub]
    H -->|TakeLock, JobOpen| B
    H -->|writes| HH[hub-health.json]
    H -->|bootstrap| LD
    H --> T
    H --> S
    H -->|writes| HF[hub folder]
    H -->|reads| US[update.json]
    C -->|ccl, ccl tui| U[tui]
    U -->|Backend| C
    C -->|ccl install, uninstall, probe| I[install]
    I -->|Install, Remove| H
    I -->|codesign| CS[codesign]
    I -->|writes| BIN[~/.local/bin/ccl]
    I -->|writes| PF[probe files]
```

## Data Ownership

| Data Store | Owner | Consumers |
|------------|-------|-----------|
| `~/Library/Application Support/ccl/projects/` | projects | cli, through the `projects` API |
| `~/Library/Application Support/ccl/motion` | projects | cli, through the `projects` API |
| `~/.claude.json` | Claude Code (external) | projects reads only |
| `~/Library/Application Support/ccl/sessions.json` | registry | none. Other components use the registry API. |
| `~/Library/Application Support/ccl/job.json`, `job.lock`, and `update.json` | lifecycle | none |
| `~/Library/Application Support/ccl/jobs/` and `logs/` | lifecycle | none |
| Launcher script files | terminal | none |
| Hub folder files in `~/Library/Application Support/ccl/hub` | hub | none |
| `~/Library/Application Support/ccl/hub-health.json` | hub | none |
| `~/Library/LaunchAgents/com.ccl.hub-supervisor.plist` | hub | none |
| `~/.local/bin/ccl` | install | none. The hub agent runs it. |
| `~/Library/Application Support/ccl/probe/` | install | none |
| `~/.claude/projects/` transcripts | Claude Code (external) | resume reads only |

## External Dependencies

| Dependency | Type | Components That Use It |
|-----------|------|----------------------|
| Terminal.app | macOS application, driven through `/usr/bin/osascript` | terminal |
| `ps` and `SIGTERM` | macOS system program and signal | sessions |
| `launchctl` | macOS system program | lifecycle |
| `brew` and `claude --version` | Homebrew and Claude Code programs | lifecycle, cli |
| `codesign` | macOS system program | install |
| `pmset` and `defaults` | macOS system programs, read only | cli |
| `bubbletea`, `lipgloss`, and `bubbles` | Go modules, linked into the binary. `THIRD_PARTY_LICENSES.md` lists them and their requirements. | tui |

## Key Architectural Decisions

- ADR-0000001: Go with the standard library only. ADR-0000028 amends it for the three charmbracelet modules of the TUI.
- ADR-0000027: The `tui` component calls a `Backend` interface and imports no other component. The `cli` component implements it.
- ADR-0000029: The `tui` component draws characters from frame lists and runs a timer only while a character animates.
- ADR-0000030: The `projects` component owns the motion setting file.
- ADR-0000028: The build links `bubbletea`, `lipgloss`, and `bubbles`, and `THIRD_PARTY_LICENSES.md` lists every linked module.
- ADR-0000002: Commands and checks register from `init`, so a step adds a file and edits no shared list.
- ADR-0000026: The project list is the only source of folders, and `ccl` reads no `~/.ccl/` file.
- ADR-0000023: The `projects` component owns one folder for each project, and no file holds config for more than one project.
- ADR-0000024: The trust check reads `~/.claude.json`, accepts only the folder's own entry, and fails closed.
- ADR-0000010: Name resolution takes an exact name, then a unique prefix, and never guesses.
- ADR-0000003: The `registry` component owns `sessions.json`, and every other component uses its API.
- ADR-0000004: The registry writes through a temp file under an `flock` lock, so a crash keeps the old file.
- ADR-0000005: The terminal component runs fixed AppleScript files and passes every value through `argv`.
- ADR-0000006: Terminal runs only a private `0700` launcher script that quotes every value.
- ADR-0000007: The resume reader takes the head and tail of each transcript and the folder from the records.
- ADR-0000008: A resume that exits within 10 seconds retries once with `--settings`, then fails.
- ADR-0000011: A close checks the tty for the session before it types, then runs `/exit`, `SIGTERM`, and the window close on an injected clock.
- ADR-0000012: The `lifecycle` job writes each phase and session state before the next action, and treats `ErrSessionOpen` as a reopen that already happened.
- ADR-0000013: The hub rewrites its folder on every start, and the folder allows five subcommands, asks for three, and denies two.
- ADR-0000014: `ccl update` and `ccl restart` start a one-shot launchd job that outlives the hub, upgrades Claude Code, and reopens the hub last.
- ADR-0000015: A launch agent runs `ccl hub ensure` at load and each minute. It takes the job lock, and it stops after three starts in ten minutes.
- ADR-0000016: `ccl install` copies the binary to `~/.local/bin/ccl` and signs it ad hoc, or with the identity in `CCL_SIGN_ID`.
- ADR-0000017: Three probes test the Automation grant, from a Terminal window, the hub's Bash tool, and a launchd job. Each runs `ccl probe terminal`.
- ADR-0000018: Each doctor check reports `ok`, `warn`, or `fail` with a fix, and only a `fail` exits 1.
