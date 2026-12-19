# Architecture Overview

> Living document. Reflects current system state. Updated after every pipeline run.
> Do not archive this file. Update it in place.

Last updated: 0000131-restart-mark-survives-a-failed-check

## System Summary

`ccl` is a macOS command-line tool written in Go. It opens, lists, closes, snapshots, restores, and resumes visible Claude Code sessions. It also updates Claude Code. Today it holds these parts:

- The entry point, the command registry, and the doctor skeleton.
- The session registry and the terminal adapter.
- The resume component, the repo catalogue, and the session opener.
- The session list and the checked close. `ccl list --prune` and the 7-day drop remove exited entries. The list also shows the live Claude Code sessions of a project folder that `ccl` did not open.
- The snapshot job that closes every session and reopens each one once.
- The update and restart job that runs in launchd, upgrades Claude Code, and reopens every session.
- The projects component, which adds, lists, and removes the folders that `ccl` opens, and stores the Remote Control setting of each. It also stores the motion setting, the notify setting, and the projects folder. A new project below that folder takes its default name from its relative path. It also stores project groups, which `ccl open --group` opens.
- The tui component, which shows the projects and sessions in one terminal screen and opens, resumes, closes, and clears sessions. Animated characters show each state, and a theme gives the screen a dark and a light palette. A drag copies text and a paste fills a prompt. Enter brings a live session forward, including an external one. Each project row shows its git branch.
- `scripts/render-tui-images.sh`, a dev tool that renders captured TUI frames to PNG with `freeze`.

## Components

| Component | Type | Purpose | Status |
|-----------|------|---------|--------|
| cli | component-pack | The `ccl` entry point, command registry, help pages, output helpers, and doctor check registry | active |
| projects | component-pack | The trust check against `~/.claude.json`, the project folders, and their Remote Control setting. It also stores the project groups | active |
| registry | component-pack | The owner of `sessions.json`, with safe writes and reconciliation | active |
| terminal | component-pack | Opens, lists, and closes Terminal windows, types one line, writes launcher scripts, and offers a fake | active |
| resume | component-pack | Reads transcripts, lists past sessions, and reopens one | active |
| sessions | component-pack | Opens a session in a window, with Remote Control only on request, records it, and closes sessions with a checked timeline | active |
| lifecycle | component-pack | Owns the job file, lock, and update status file. Closes and reopens the sessions exactly once, and runs the update and restart as a launchd job | active |
| tui | component-pack | The terminal screen with a project pane and a detail pane. It calls a backend to add, remove, rename, open, resume, close, and update | active |
| install | component-pack | Copies and signs the binary at a fixed path, removes files left by an earlier hub install, and probes the Terminal Automation grant | active |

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
    C -->|git status| G[git]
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
    C -->|ccl, ccl tui| U[tui]
    U -->|Backend| C
    C -->|ccl install, uninstall, probe| I[install]
    I -->|bootout, delete| OLD[old hub files]
    I -->|codesign| CS[codesign]
    I -->|writes| BIN[~/.local/bin/ccl]
    I -->|writes| PF[probe files]
```

## Data Ownership

| Data Store | Owner | Consumers |
|------------|-------|-----------|
| `~/Library/Application Support/ccl/projects/` | projects | cli, through the `projects` API |
| `~/Library/Application Support/ccl/groups/` | projects | cli, through the `projects` API |
| `~/Library/Application Support/ccl/motion` | projects | cli, through the `projects` API |
| `~/Library/Application Support/ccl/notify` | projects | cli, through the `projects` API |
| `~/.claude.json` | Claude Code (external) | projects reads only |
| `~/Library/Application Support/ccl/sessions.json` | registry | none. Other components use the registry API. |
| `~/Library/Application Support/ccl/job.json`, `job.lock`, and `update.json` | lifecycle | none |
| `~/Library/Application Support/ccl/jobs/` and `logs/` | lifecycle | none |
| Launcher script files | terminal | none |
| `~/.local/bin/ccl` | install | none |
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
| `git` | program on the `PATH`, read only | cli |
| `charm.land/bubbletea/v2`, `charm.land/lipgloss/v2`, and `charm.land/bubbles/v2` | Go modules, linked into the binary. `THIRD_PARTY_LICENSES.md` lists them and their requirements. | tui |

## Key Architectural Decisions

- ADR-0000001: Go with the standard library only. ADR-0000028 amends it for the three charmbracelet modules of the TUI, and ADR-0000034 moves them to their v2 paths.
- ADR-0000027: The `tui` component calls a `Backend` interface and imports no other component. The `cli` component implements it.
- ADR-0000042: The `cli` component reads git state with the file system monitor off and no optional lock.
- ADR-0000029: The `tui` component draws characters from frame lists and runs a timer only while a character animates.
- ADR-0000044: The `projects` component owns the project groups and updates them on a project rename or remove.
- ADR-0000030: The `projects` component owns the motion setting file.
- ADR-0000037: The `projects` component owns the projects folder setting and the default name rule.
- ADR-0000036: `scripts/install.sh` builds `ccl` with the newest tag as its version, and `ccl install` warns on a `dev` binary.
- ADR-0000031: `ccl hub` and the `hub` component go, and `ccl install` and `ccl uninstall` delete the old supervisor job, plist, and hub files.
- ADR-0000028: The build links the three Charm modules of the TUI, and `THIRD_PARTY_LICENSES.md` lists every linked module.
- ADR-0000040: The `tui` component copies and pastes through `Backend.Copy` and `Backend.Paste`. The `cli` backend runs `pbcopy` and `pbpaste`.
- ADR-0000034: The `tui` component imports the v2 Charm modules, so no `ccl` command queries the terminal at start-up.
- ADR-0000035: The `registry` component reads the status of each session from the files that Claude Code writes, and adds the `waiting` status.
- ADR-0000043: The `registry` component reads the start of an external wait from `statusUpdatedAt`.
- ADR-0000045: The `registry` component marks the sessions that a restart ended, and reads the boot time through `sysctl`.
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
- ADR-0000013 (superseded by ADR-0000031): The hub rewrites its folder on every start, and the folder allows five subcommands, asks for three, and denies two.
- ADR-0000014: `ccl update` and `ccl restart` start a one-shot launchd job that outlives the session, upgrades Claude Code, and reopens every session.
- ADR-0000015 (superseded by ADR-0000031): A launch agent runs `ccl hub ensure` at load and each minute. It takes the job lock, and it stops after three starts in ten minutes.
- ADR-0000016: `ccl install` copies the binary to `~/.local/bin/ccl` and signs it ad hoc, or with the identity in `CCL_SIGN_ID`.
- ADR-0000017: Two probes test the Automation grant, from a Terminal window and a launchd job. Each runs `ccl probe terminal`.
- ADR-0000018: Each doctor check reports `ok`, `warn`, or `fail` with a fix, and only a `fail` exits 1.
