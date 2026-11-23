# Architecture Overview

> Living document. Reflects current system state. Updated after every pipeline run.
> Do not archive this file. Update it in place.

Last updated: 0000004-terminal-adapter

## System Summary

`ccl` is a macOS command-line tool written in Go. It will open, close, resume, and update visible Claude Code sessions. Today it holds the entry point, the command registry, the doctor skeleton, the session registry, and the terminal adapter.

## Components

| Component | Type | Purpose | Status |
|-----------|------|---------|--------|
| cli | component-pack | The `ccl` entry point, command registry, output helpers, and doctor check registry | active |
| registry | component-pack | The owner of `sessions.json`, with safe writes and reconciliation | active |
| terminal | component-pack | Opens and closes Terminal windows, writes launcher scripts, and offers a fake | active |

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
```

## Data Ownership

| Data Store | Owner | Consumers |
|------------|-------|-----------|
| `~/Library/Application Support/ccl/sessions.json` | registry | none. Other components use the registry API. |
| Launcher script files | terminal | none |

## External Dependencies

| Dependency | Type | Components That Use It |
|-----------|------|----------------------|
| Terminal.app | macOS application, driven through `/usr/bin/osascript` | terminal |

## Key Architectural Decisions

- ADR-0000001: Go with the standard library only, so `go.mod` holds no `require` line.
- ADR-0000002: Commands and checks register from `init`, so a step adds a file and edits no shared list.
- ADR-0000003: The `registry` component owns `sessions.json`, and every other component uses its API.
- ADR-0000004: The registry writes through a temp file under an `flock` lock, so a crash keeps the old file.
- ADR-0000005: The terminal component runs fixed AppleScript files and passes every value through `argv`.
- ADR-0000006: Terminal runs only a private `0700` launcher script that quotes every value.
