# Architecture Overview

> Living document. Reflects current system state. Updated after every pipeline run.
> Do not archive this file. Update it in place.

Last updated: 0000008-repo-catalogue

## System Summary

`ccl` is a macOS command-line tool written in Go. Its aim is to open, close, resume, and update visible Claude Code sessions. Today it holds the entry point, the command registry, the doctor skeleton, and a repo catalogue.

## Components

| Component | Type | Purpose | Status |
|-----------|------|---------|--------|
| cli | component-pack | The `ccl` entry point, command registry, output helpers, and doctor check registry | active |
| repos | component-pack | The repo config, the root scan, and name resolution | active |

## Communication Patterns

```mermaid
flowchart LR
    M[main] -->|Run| R[registry]
    R -->|dispatch| C[command files]
    C -->|RegisterCheck| D[doctor checks]
    C -->|ccl repos| P[repos]
    P -->|read| F[~/.ccl/repos.json]
```

## Data Ownership

| Data Store | Owner | Consumers |
|------------|-------|-----------|
| `~/.ccl/repos.json` | repos | cli, through the `repos` API |

## External Dependencies

| Dependency | Type | Components That Use It |
|-----------|------|----------------------|
| none | none | none |

## Key Architectural Decisions

- ADR-0000001: Go with the standard library only, so `go.mod` holds no `require` line.
- ADR-0000002: Commands and checks register from `init`, so a step adds a file and edits no shared list.
- ADR-0000003: The `repos` component owns the repo config, and `cli` calls it through a Go API.
- ADR-0000004: Name resolution takes an exact name, then a unique prefix, and never guesses.
