# Decisions Index

> Living document. Index of all ADRs across all features. Updated after every pipeline run.
> Do not archive this file. Update it in place.

Last updated: 0000008-repo-catalogue

## All Architecture Decision Records

| ADR | Title | Feature | Status | Summary |
|-----|-------|---------|--------|---------|
| ADR-0000001 | Build ccl in Go with the standard library only | 0000002-scaffold-and-gates | active | No third-party module, so the audit surface stays small. |
| ADR-0000002 | Register commands and checks from init functions | 0000002-scaffold-and-gates | active | A step adds a file and edits no shared list. |
| ADR-0000003 | The repos component owns the repo config | 0000008-repo-catalogue | active | One owner for the config, and `cli` calls it through a Go API. |
| ADR-0000004 | Name resolution never guesses | 0000008-repo-catalogue | active | Exact name, then unique prefix, else a failure that names the candidates. |

## Status Definitions

| Status | Meaning |
|--------|---------|
| active | Decision stands. Implementation follows it. |
| superseded | A later ADR replaced it. The ADR body names the later one. |
| amended | The core decision stands but its conditions or scope changed. |
