# Architecture Overview

> Living document. Reflects current system state. Updated after every pipeline run.
> Do not archive this file. Update it in place.

Last updated: 0000002-scaffold-and-gates

## System Summary

`ccl` is a macOS command-line tool written in Go. It will open, close, resume, and update visible Claude Code sessions. Today it holds the entry point, the command registry, and the doctor skeleton.

## Components

| Component | Type | Purpose | Status |
|-----------|------|---------|--------|
| cli | component-pack | The `ccl` entry point, command registry, output helpers, and doctor check registry | active |

## Communication Patterns

```mermaid
flowchart LR
    M[main] -->|Run| R[registry]
    R -->|dispatch| C[command files]
    C -->|RegisterCheck| D[doctor checks]
```

## Data Ownership

| Data Store | Owner | Consumers |
|------------|-------|-----------|
| none | none | none |

## External Dependencies

| Dependency | Type | Components That Use It |
|-----------|------|----------------------|
| none | none | none |

## Key Architectural Decisions

- ADR-0000001: Go with the standard library only, so `go.mod` holds no `require` line.
- ADR-0000002: Commands and checks register from `init`, so a step adds a file and edits no shared list.
