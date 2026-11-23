# Architecture Overview

> Living document. Reflects current system state. Updated after every pipeline run.
> Do not archive this file. Update it in place.

Last updated: 0000004-terminal-adapter

## System Summary

`ccl` is a macOS command-line tool written in Go. It will open, close, resume, and update visible Claude Code sessions. Today it holds the entry point, the command registry, the doctor skeleton, and the terminal adapter.

## Components

| Component | Type | Purpose | Status |
|-----------|------|---------|--------|
| cli | component-pack | The `ccl` entry point, command registry, output helpers, and doctor check registry | active |
| terminal | component-pack | Opens and closes Terminal windows, writes launcher scripts, and offers a fake | active |

## Communication Patterns

```mermaid
flowchart LR
    M[main] -->|Run| R[registry]
    R -->|dispatch| C[command files]
    C -->|RegisterCheck| D[doctor checks]
    T[Terminal interface] --> A[AppleScript adapter]
    T --> F[fake]
    A -->|osascript file argv| S[Terminal.app]
    A -->|writes| L[launcher script]
```

## Data Ownership

| Data Store | Owner | Consumers |
|------------|-------|-----------|
| Launcher script files | terminal | none |

## External Dependencies

| Dependency | Type | Components That Use It |
|-----------|------|----------------------|
| Terminal.app | macOS application, driven through `/usr/bin/osascript` | terminal |

## Key Architectural Decisions

- ADR-0000001: Go with the standard library only, so `go.mod` holds no `require` line.
- ADR-0000002: Commands and checks register from `init`, so a step adds a file and edits no shared list.
- ADR-0000003: The terminal component runs fixed AppleScript files and passes every value through `argv`.
- ADR-0000004: Terminal runs only a private `0700` launcher script that quotes every value.
