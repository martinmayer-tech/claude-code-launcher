# Decisions Index

> Living document. Index of all ADRs across all features. Updated after every pipeline run.
> Do not archive this file. Update it in place.

Last updated: 0000004-terminal-adapter

## All Architecture Decision Records

| ADR | Title | Feature | Status | Summary |
|-----|-------|---------|--------|---------|
| ADR-0000001 | Build ccl in Go with the standard library only | 0000002-scaffold-and-gates | active | No third-party module, so the audit surface stays small. |
| ADR-0000002 | Register commands and checks from init functions | 0000002-scaffold-and-gates | active | A step adds a file and edits no shared list. |
| ADR-0000003 | Run fixed AppleScript files and pass values through argv | 0000004-terminal-adapter | active | User text never enters AppleScript source. |
| ADR-0000004 | Run Claude Code through a private launcher script | 0000004-terminal-adapter | active | Terminal runs only a `0700` script that quotes every value. |

## Status Definitions

| Status | Meaning |
|--------|---------|
| active | Decision stands. Implementation follows it. |
| superseded | A later ADR replaced it. The ADR body names the later one. |
| amended | The core decision stands but its conditions or scope changed. |
