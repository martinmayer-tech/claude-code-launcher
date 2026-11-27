# Execution Plan - Project config and ccl project commands

> Every requirement traces to a user story or acceptance criterion.

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000049-project-config
**Version:** 0.13.0
**Status:** active

## Active Skills

| Skill | Scope | Purpose |
|-------|-------|---------|
| none | plan | No capability skill applies. |

## Functional Requirements Directory

| File | Requirement |
|------|------------|
| [req-001-trust-check.md](requirements/req-001-trust-check.md) | The trust check reads `~/.claude.json` and fails closed. |
| [req-002-add-project.md](requirements/req-002-add-project.md) | `ccl project add` writes the project and opens the first session. |
| [req-003-list-projects.md](requirements/req-003-list-projects.md) | `ccl project list` shows each project in a new process. |
| [req-004-remove-project.md](requirements/req-004-remove-project.md) | `ccl project remove` deletes the project folder only. |

## Non-Functional Requirements

| ID | Category | Requirement | Target | Measurement |
|----|----------|------------|--------|-------------|
| NFR-001 | Security | The trust check fails closed | A missing file, key, or flag never passes | CI test with fakes |
| NFR-002 | Security | A project name never escapes `projects/` | Every name that fails `^[A-Za-z0-9._-]+$` fails before a path join | CI test with `../x` |
| NFR-003 | Quality | Coverage holds | At least 80% of statements in the module | `scripts/coverage-gate.sh 80` |

## API Summary

The feature adds no HTTP API. It adds three commands.

| Command | Description | Feature |
|---------|-------------|---------|
| `ccl project add {path} [--name {name}]` | Check trust, write the project, open the first session | project config |
| `ccl project list` | Print each project and its folder | project config |
| `ccl project remove {name}` | Delete the project folder | project config |

## Data Model Summary

| Entity | Owner Component | Key Fields | Relationships |
|--------|----------------|------------|--------------|
| Project | projects | name (folder name), `path` file | none |

## Component Interactions

```mermaid
flowchart LR
    CLI[cli] -->|Go call| P[projects]
    CLI -->|Go call| S[sessions]
    P -->|read only| C[~/.claude.json]
```

## Test impact

| Cause | Test | Unit |
|-------|------|------|
| Backlog entry id 0000042 | none found | U-docs |
| New test file | repo-wide style test `test-0000164-req-008` does not scan Go tests | U-projects |
| Reference file edit | none found | U-docs |
| Fixture-pinned line | none found | U-docs |
| Skill count, skill-text budget, size cap, workflow edit | none found | none |

## Branch-point reads

| File | Commit read | Unit |
|------|-------------|------|
| src/cli/cli.go | 6d42d35 | U-cli |
| src/cli/component.yml | 3112a9c | U-docs |
| docs/component-registry.md | 17dfa49 | U-docs |
| docs/user-guide.md | 77b1206 | U-docs |
| docs/dependency-graph.md | 1520258 | U-docs |
| docs/architecture-overview.md | 3112a9c | U-docs |
| product.yml | 3112a9c | U-docs |
| src/projects/trust.go | new | U-projects |
| src/projects/store.go | new | U-projects |
| src/cli/project.go | new | U-cli |

## Concurrency plan

| Unit | Depends on | Writes | Batch | Sequential reason | Shared resources |
|------|-----------|--------|-------|-------------------|------------------|
| U-projects | none | `src/projects/*.go`, `src/projects/*_test.go` | 1 | The next unit calls its API | none |
| U-cli | U-projects | `src/cli/project.go`, `src/cli/project_test.go` | 2 | Calls the projects API | none |
| U-docs | U-projects, U-cli | `src/projects/docs/*`, `src/cli/docs/*`, `src/cli/component.yml`, `docs/*`, `product.yml` | 3 | Describes the finished code | none |

## Assumptions

| ID | Assumption | Impact if Wrong |
|----|-----------|----------------|
| A-001 | `~/.claude.json` holds `projects` keyed by folder path, with a boolean `hasTrustDialogAccepted` | The check refuses every folder |
| A-002 | A symbolic link can make a folder path differ from its key | The check refuses a trusted folder |

## Open Questions

None.
