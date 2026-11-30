# Execution Plan - Project add saves config only

> Every requirement traces to a user story or acceptance criterion.

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000077-project-add-config-only
**Version:** 0.21.0
**Status:** active

## Active Skills

| Skill | Scope | Purpose |
|-------|-------|---------|
| none | plan | No capability skill applies. |

## Functional Requirements Directory

| File | Requirement |
|------|------------|
| [req-001-add-saves-config-only.md](requirements/req-001-add-saves-config-only.md) | `project add` saves the project and opens no window. |
| [req-002-next-command-hint.md](requirements/req-002-next-command-hint.md) | The success line names `ccl open`. |

## Non-Functional Requirements

| ID | Category | Requirement | Target | Measurement |
|----|----------|------------|--------|-------------|
| NFR-001 | Behaviour | `project add` opens no window | 0 `Open` calls | A test with a fake session backend counts calls |
| NFR-002 | Quality | Coverage holds | At least 80% of statements across the repo | `scripts/coverage-gate.sh 80` |

## API Summary

The feature adds no HTTP API. It changes the output of one command.

| Command | Description | Feature |
|---------|-------------|---------|
| `ccl project add {path} [--name {name}]` | Checks trust, saves the project, prints the next command. Opens no window. | REQ-001, REQ-002 |

## Data Model Summary

The feature changes no data. `projects` still owns `projects/{name}/`.

| Entity | Owner Component | Key Fields | Relationships |
|--------|----------------|------------|--------------|
| project folder | projects | `path`, `remote-control` | none |

## Component Interactions

```mermaid
flowchart LR
    Add[ccl project add] -->|CheckTrusted, Add| Proj[projects]
    Open[ccl open] -->|Open| Sess[sessions]
```

## ADR decisions

No ADR applies. The step removes one call, adds no library, and changes no data ownership.

## Test impact

| Cause | Test | Unit |
|-------|------|------|
| Backlog entry id 0000072 | none found | U-code |
| New test file | none added. `src/cli/project_test.go` gains one case. | U-code |
| Old success line | `src/cli/project_test.go` builds an opener and reads the old line | U-code |
| Old help text | `src/cli/help_test.go:116` expects `Terminal window` on the `project add` page | U-code |
| Doc trace tests | `src/cli/docs_repos_removed_test.go` scans living docs for repo traces | U-docs |
| Skill count, skill-text budget, size cap, workflow edit | none found | none |

## Branch-point reads

| File | Commit read | Unit |
|------|-------------|------|
| src/cli/project.go | d598f77 | U-code |
| src/cli/project_test.go | d598f77 | U-code |
| src/cli/help.go | d598f77 | U-code |
| src/cli/help_test.go | d598f77 | U-code |
| src/cli/component.yml | d598f77 | U-docs |
| src/cli/docs/interface-contract.md | d598f77 | U-docs |
| src/cli/docs/purpose.md | ee22f29 | U-docs |
| src/projects/docs/interface-contract.md | 47d0003 | U-docs |
| docs/user-guide.md | 2b95a60 | U-docs |
## Concurrency plan

| Unit | Depends on | Writes | Batch | Sequential reason | Shared resources |
|------|-----------|--------|-------|-------------------|------------------|
| U-code | none | `src/cli/project.go`, `src/cli/project_test.go`, `src/cli/help.go`, `src/cli/help_test.go` | 1 | Changes the code that the docs describe | none |
| U-docs | U-code | `src/cli/docs/*`, `src/cli/component.yml`, `src/projects/docs/*`, `docs/user-guide.md`, `plan/changelog/*` | 2 | Describes the finished code | none |

## Assumptions

| ID | Assumption | Impact if Wrong |
|----|-----------|----------------|
| A-001 | No script reads `sessionId` or `windowId` from the `project add` JSON | That script breaks |

## Open Questions

None.
