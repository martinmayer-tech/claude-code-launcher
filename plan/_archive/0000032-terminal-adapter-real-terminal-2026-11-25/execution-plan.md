# Execution Plan - Terminal adapter works on real Terminal

> Every requirement traces to a user story.

**Skill:** [plan](../skills/ravintio-plan/SKILL.md)
**Feature:** 0000032-terminal-adapter-real-terminal
**Version:** 0.12.1
**Status:** active

## Active Skills

| Skill | Scope | Purpose |
|-------|-------|---------|
| None | plan | No capability skills. |

## Functional Requirements Directory

| File | Requirement |
|------|------------|
| [req-001-tab-separator.md](requirements/req-001-tab-separator.md) | Scripts write a tab character and the parser rejects the word `tab` |
| [req-002-fast-list.md](requirements/req-002-fast-list.md) | `list.applescript` reads in bulk and ends within 5 seconds |
| [req-003-launcher-kept.md](requirements/req-003-launcher-kept.md) | `Open` keeps the launcher after a parse failure or timeout |
| [req-004-named-doctor-fix.md](requirements/req-004-named-doctor-fix.md) | Each doctor fix names its failure |
| [req-005-ignore-binary.md](requirements/req-005-ignore-binary.md) | `.gitignore` holds `/ccl` |
| [req-006-close-busy-window.md](requirements/req-006-close-busy-window.md) | `Close` closes a window that runs a program |

## Non-Functional Requirements

| ID | Category | Requirement | Target | Measurement |
|----|----------|------------|--------|-------------|
| NFR-001 | Performance | `list.applescript` call time | Under 5 seconds with 9 windows open | `time osascript src/terminal/scripts/list.applescript` |
| NFR-002 | Security | No caller text in AppleScript source | 0 caller values in script files | Existing embedded-source test |

## API Summary

No HTTP API. The Go interface of `terminal` stays unchanged.

## Data Model Summary

No data. Neither component owns data.

## Component Interactions

```mermaid
flowchart LR
    A[install probes] -->|Open, Close, List| B[terminal adapter]
    B -->|osascript| C[Terminal.app]
```

## Test impact

| Cause | Test | Unit |
|-------|------|------|
| Backlog entry id 0000033 | none found | U1 |
| Reference file edit | none found | U1 |
| Fixture-pinned line | none found | U1 |
| New test file | none found | U1 |
| Script path read by tests | `src/terminal/osascript_test.go`, `src/terminal/launcher_test.go` | U1 |
| Fix text | `src/install` tests that match the fix string | U2 |

## Branch-point reads

| File | Commit read | Unit |
|------|-------------|------|
| `src/terminal/osascript.go` | 6d42d35 | U1 |
| `src/terminal/scripts/open.applescript` | 6d42d35 | U1 |
| `src/terminal/scripts/list.applescript` | 6d42d35 | U1 |
| `src/terminal/osascript_test.go` | 6d42d35 | U1 |
| `src/install/probe.go` | 6d42d35 | U2 |
| `src/install/contexts.go` | 6d42d35 | U2 |
| `.gitignore` | 6d42d35 | U3 |
| `src/terminal/docs/`, `src/install/docs/`, both `component.yml` | 6d42d35 | U4 |

## Concurrency plan

| Unit | Depends on | Writes | Batch | Sequential reason | Shared resources |
|------|-----------|--------|-------|-------------------|------------------|
| U1 | none | `src/terminal/` | 1 | none | none |
| U2 | none | `src/install/probe.go`, its tests | 1 | none | none |
| U3 | none | `.gitignore`, a test | 1 | none | none |
| U4 | U1, U2, U3 | `src/terminal/docs/`, `src/install/docs/`, both `component.yml`, `docs/` | 2 | The docs describe the final code. | none |

## Assumptions

| ID | Assumption | Impact if Wrong |
|----|-----------|----------------|
| A-001 | `character id 9` returns a tab inside the `tell` block. | The real-Terminal suite fails. |

## Open Questions

None.
