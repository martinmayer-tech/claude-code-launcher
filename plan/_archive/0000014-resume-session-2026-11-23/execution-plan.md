# Execution Plan - Resume a past session

> Every requirement traces to a user story and acceptance criteria.

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000014-resume-session
**Version:** 0.4.0
**Status:** active

## Active Skills

| Skill | Scope | Purpose |
|-------|-------|---------|
| none | plan | No capability skill applies. |

## Functional Requirements Directory

Functional requirements live in `plan/current/requirements/`, one user story per file.

| File | Requirement |
|------|------------|
| [req-001-transcript-reader.md](requirements/req-001-transcript-reader.md) | Read the folder, id, and title from the head and tail of a transcript |
| [req-002-session-list.md](requirements/req-002-session-list.md) | List the past sessions of a repo |
| [req-003-resume-command.md](requirements/req-003-resume-command.md) | Reopen one session with Remote Control on |
| [req-004-open-session-refusal.md](requirements/req-004-open-session-refusal.md) | Refuse a session that is open |
| [req-005-failed-resume.md](requirements/req-005-failed-resume.md) | Retry once with `--settings`, then fail |

## Non-Functional Requirements

| ID | Category | Requirement | Target | Measurement |
|----|----------|------------|--------|-------------|
| NFR-001 | Quality | Statement coverage | 80% or more | `go tool cover -func` total in CI |
| NFR-002 | Security | Third-party Go modules | 0 | `go.mod` holds no `require` line |
| NFR-003 | Performance | Bytes read from each transcript | 128 KiB at most | A test with a 5 MiB fixture counts bytes read |
| NFR-004 | Reliability | Parser panics on any input | 0 | A table of malformed inputs |

## API Summary

The step builds no network API. The Go API and the command are in `src/resume/docs/interface-contract.md`.

| Method | Path | Description | Feature |
|--------|------|-------------|---------|
| none | none | none | none |

## Data Model Summary

The `resume` component owns no data. It reads transcripts that Claude Code owns and writes only through the registry API.

| Entity | Owner Component | Key Fields | Relationships |
|--------|----------------|------------|--------------|
| Transcript | Claude Code (external) | sessionId, cwd, title | Read by `resume` |
| Registry entry | registry | name, sessionId, windowId, tty | Written by `resume` through `Add` and `Update` |

## Component Interactions

```mermaid
flowchart LR
    U[ccl resume] --> L[session list]
    L --> R[transcript reader]
    R --> T[(projects folder)]
    U --> S[resume logic]
    S -->|Open, Close| W[Terminal interface]
    S -->|Add, Update, List| G[registry]
    S -->|ps| P[process list]
```

## Test impact

| Cause | Test | Unit |
|-------|------|------|
| Workflow job or step edit | none found. The step leaves `go.yml` and `ravintio.yml` alone. | none |
| Backlog entry id | none found. The pull-in deleted entry 0000015 and rebuilt the index. | none |
| New test file | repo-wide style tests only. The Go tests live in `src/resume/` and `src/cli/`. | U1 |
| Command registry | `src/cli/cli_test.go` and `gates_test.go` read the registered commands. The new command must keep them green. | U3 |

## Branch-point reads

| File | Commit read | Unit |
|------|-------------|------|
| `src/resume/` | new | U1 |
| `src/cli/resume.go` | new | U3 |
| `src/resume/component.yml` | new | U4 |
| `src/cli/component.yml` | 37cb524 | U4 |
| `src/cli/docs/interface-contract.md` | 37cb524 | U4 |
| `docs/component-registry.md` | 019d819 | U4 |
| `docs/architecture-overview.md` | 019d819 | U4 |
| `docs/decisions-index.md` | 019d819 | U4 |
| `docs/dependency-graph.md` | 019d819 | U4 |
| `product.yml` | 019d819 | U4 |

## Concurrency plan

| Unit | Depends on | Writes | Batch | Sequential reason | Shared resources |
|------|-----------|--------|-------|-------------------|------------------|
| U1 | none | src/resume/ (transcript reader, tests) | 1 | Every later unit uses the reader. | none |
| U2 | U1 | src/resume/ (session list, tests) | 2 | The list calls the reader. | none |
| U3 | U2 | src/resume/ (resume logic, tests), src/cli/resume.go and its test | 3 | The command calls the list and the resume logic. | none |
| U4 | U3 | docs/, src/resume/component.yml, src/resume/docs/, src/cli/component.yml, src/cli/docs/, product.yml | 4 | The manifest and docs describe the finished code. | none |

## Assumptions

| ID | Assumption | Impact if Wrong |
|----|-----------|----------------|
| A-001 | Conversation records carry `cwd` and `sessionId`, and a `-p` run has `entrypoint` `sdk-cli`. | The reader lists a `-p` run or skips a session. |
| A-002 | `claude --resume {id}` finds a session from the folder it starts in. | The human-run check fails and the step records it. |

## Open Questions

| ID | Question | Blocking |
|----|----------|----------|
| none | none | none |
