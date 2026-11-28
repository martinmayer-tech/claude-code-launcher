# Execution Plan - Remove repos.json and the root search

> Every requirement traces to a user story or acceptance criterion.

**Skill:** [plan](../../ravintio-zero/skills/ravintio-plan/SKILL.md)
**Feature:** 0000051-remove-repo-search
**Version:** 0.15.0
**Status:** active

## Active Skills

| Skill | Scope | Purpose |
|-------|-------|---------|
| none | plan | No capability skill applies. |

## Functional Requirements Directory

| File | Requirement |
|------|------------|
| [req-001-open-by-project-name.md](requirements/req-001-open-by-project-name.md) | `ccl open` and `ccl resume` accept a project name and nothing else. |
| [req-002-remove-repos-component.md](requirements/req-002-remove-repos-component.md) | `ccl repos` and the `repos` component go. |
| [req-003-no-code-reads-ccl-folder.md](requirements/req-003-no-code-reads-ccl-folder.md) | A guard test keeps `.ccl/` out of the shipped code. |
| [req-004-doctor-reports-old-file.md](requirements/req-004-doctor-reports-old-file.md) | `ccl doctor` reports an old `~/.ccl/repos.json` as unused. |

## Non-Functional Requirements

| ID | Category | Requirement | Target | Measurement |
|----|----------|------------|--------|-------------|
| NFR-001 | Security | A name never reaches a path join before it passes the name rule | A name with `/` or `..` fails before any file access | CI test with fakes |
| NFR-002 | Quality | Coverage holds | At least 80% of statements in the module | `scripts/coverage-gate.sh 80` |

## API Summary

The feature adds no HTTP API. It removes one command and changes the argument of two.

| Command | Description | Feature |
|---------|-------------|---------|
| `ccl open {name}` | Opens the project of that name | project name only |
| `ccl resume {name} [{id}]` | Lists or resumes sessions of the project | project name only |
| `ccl repos` | Removed. `ccl project list` replaces it. | removal |

## Data Model Summary

| Entity | Owner Component | Key Fields | Relationships |
|--------|----------------|------------|--------------|
| Project | projects | name, `path` file, `remote-control` file | none |
| Repo config | none after this step | `roots`, `aliases` | none |

## Component Interactions

```mermaid
flowchart LR
    CLI[cli] -->|Store.Get| P[projects]
    CLI -->|Request| S[sessions]
    CLI -->|Request| R[resume]
```

## Test impact

| Cause | Test | Unit |
|-------|------|------|
| Backlog entry id 0000046 | none found | U-docs |
| New test file | repo-wide style test `test-0000164-req-008` does not scan Go tests | U-remove |
| Reference file edit | none found | U-docs |
| Fixture-pinned line | none found | U-docs |
| Move of a source file | `grep -rn "src/repos" src/*/tests ravintio-zero/tests` finds none | U-remove |
| Helpers `withRepoEnv` and `gitRepo` in `src/cli/repos_test.go` | `open_test.go` and `resume_test.go` call them | U-cli |
| Skill count, skill-text budget, size cap, workflow edit | none found | none |

## Branch-point reads

| File | Commit read | Unit |
|------|-------------|------|
| src/cli/open.go | 3341edc | U-cli |
| src/cli/resume.go | 3341edc | U-cli |
| src/cli/repos.go | 6d42d35 | U-cli |
| src/cli/doctor.go | 6d42d35 | U-cli |
| src/cli/doctor_checks.go | 3c4e4d8 | U-cli |
| src/cli/open_test.go | 3341edc | U-cli |
| src/cli/resume_test.go | 3341edc | U-cli |
| src/cli/repos_test.go | 6d42d35 | U-cli |
| src/repos | 6d42d35 | U-remove |
| product.yml | 3341edc | U-remove |
| src/cli/component.yml | 3341edc | U-docs |
| docs/user-guide.md | 3341edc | U-docs |
| docs/component-registry.md | 3341edc | U-docs |
| docs/dependency-graph.md | 3341edc | U-docs |
| docs/architecture-overview.md | 3341edc | U-docs |
| docs/decisions-index.md | 3341edc | U-docs |

## Concurrency plan

| Unit | Depends on | Writes | Batch | Sequential reason | Shared resources |
|------|-----------|--------|-------|-------------------|------------------|
| U-cli | none | `src/cli/open.go`, `src/cli/resume.go`, `src/cli/repos.go`, `src/cli/doctor.go`, `src/cli/doctor_checks.go`, `src/cli/*_test.go` | 1 | Every file sits in the `cli` package, so one writer avoids conflicts | none |
| U-remove | U-cli | `src/repos/`, `product.yml`, one guard test in `src/cli/` | 2 | Needs the human to approve the destructive change | none |
| U-docs | U-cli, U-remove | `src/*/docs/*`, `src/*/component.yml`, `docs/*`, `plan/changelog/*` | 3 | Describes the finished code | none |

## Assumptions

| ID | Assumption | Impact if Wrong |
|----|-----------|----------------|
| A-001 | Nobody uses `ccl` yet | A user loses the old short names until they add projects |

## Open Questions

None.
