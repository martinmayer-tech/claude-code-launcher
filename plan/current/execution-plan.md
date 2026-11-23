# Execution Plan - Terminal adapter

> Every requirement traces to a user story and acceptance criteria.

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000004-terminal-adapter
**Version:** 0.2.0
**Status:** active

## Active Skills

| Skill | Scope | Purpose |
|-------|-------|---------|
| none | plan | No capability skill applies. |

## Functional Requirements Directory

Functional requirements live in `plan/current/requirements/`, one user story per file.

| File | Requirement |
|------|------------|
| [req-001-terminal-interface.md](requirements/req-001-terminal-interface.md) | Define the Terminal interface and a fake |
| [req-002-launcher-script.md](requirements/req-002-launcher-script.md) | Write a private launcher script with quoted arguments |
| [req-003-applescript-adapter.md](requirements/req-003-applescript-adapter.md) | Run fixed AppleScript files through osascript with argv |
| [req-004-timeouts-and-errors.md](requirements/req-004-timeouts-and-errors.md) | Time out each call and map osascript errors |
| [req-005-contract-suite.md](requirements/req-005-contract-suite.md) | Run one contract suite on the fake and real Terminal |

## Non-Functional Requirements

| ID | Category | Requirement | Target | Measurement |
|----|----------|------------|--------|-------------|
| NFR-001 | Quality | Statement coverage | 80% or more | `go tool cover -func` total in CI |
| NFR-002 | Security | Third-party Go modules | 0 | `go.mod` holds no `require` line |
| NFR-003 | Reliability | Call time | Each call ends within its timeout, 15 seconds by default | A test with a runner that waits for its context |

## API Summary

The step builds no network API. The Go interface is in the requirements and in `src/terminal/docs/interface-contract.md`.

| Method | Path | Description | Feature |
|--------|------|-------------|---------|
| none | none | none | none |

## Data Model Summary

The `terminal` component owns the launcher script files and no session data.

| Entity | Owner Component | Key Fields | Relationships |
|--------|----------------|------------|--------------|
| Launcher script | terminal | path, mode `0700` | One per open window |

## Component Interactions

```mermaid
flowchart LR
    C[caller] -->|Open, Close| T[Terminal interface]
    T --> A[AppleScript adapter]
    T --> F[fake]
    A -->|writes| L[launcher script]
    A -->|osascript file argv| S[Terminal.app]
    S -->|runs| L
```

## Test impact

| Cause | Test | Unit |
|-------|------|------|
| Workflow job or step edit | none found. The step leaves `go.yml` and `ravintio.yml` alone. | none |
| Backlog entry id | none found. The pull-in deleted entry 0000005 and rebuilt the index. | none |
| New test file | repo-wide style tests only. The Go tests live in `src/terminal/`. | U1 |
| File-gate scan | `scripts/file-gates.sh` compiles each `.applescript` file, so U2 adds two files that must compile. | U2 |

## Branch-point reads

| File | Commit read | Unit |
|------|-------------|------|
| `src/terminal/` | new | U1 |
| `src/terminal/scripts/open.applescript` | new | U2 |
| `src/terminal/scripts/close.applescript` | new | U2 |
| `src/terminal/component.yml` | new | U4 |
| `docs/component-registry.md` | 37cb524 | U4 |
| `docs/architecture-overview.md` | 37cb524 | U4 |
| `docs/decisions-index.md` | 37cb524 | U4 |
| `docs/dependency-graph.md` | 37cb524 | U4 |

## Concurrency plan

| Unit | Depends on | Writes | Batch | Sequential reason | Shared resources |
|------|-----------|--------|-------|-------------------|------------------|
| U1 | none | src/terminal/ (types, fake, launcher, tests) | 1 | Every later unit uses its types and launcher writer. | none |
| U2 | U1 | src/terminal/ (adapter, scripts, tests) | 2 | The adapter uses the types and the launcher writer from U1. | none |
| U3 | U2 | src/terminal/ (contract suite) | 3 | The suite runs the fake and the adapter. | none |
| U4 | U3 | docs/, src/terminal/component.yml, src/terminal/docs/ | 4 | The manifest and docs describe the finished code. | none |

## Assumptions

| ID | Assumption | Impact if Wrong |
|----|-----------|----------------|
| A-001 | `/usr/bin/osascript` exists on macOS. | The adapter returns a clear error. |
| A-002 | Terminal reports a window id and a tab tty through AppleScript. | The human-run real suite fails and the step records it. |

## Open Questions

| ID | Question | Blocking |
|----|----------|----------|
| none | none | none |
