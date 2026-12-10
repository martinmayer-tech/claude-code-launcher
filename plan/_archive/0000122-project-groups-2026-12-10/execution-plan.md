# Execution Plan - Project groups

**Feature:** 0000122-project-groups
**Version:** 0.33.0
**Status:** active

## Active Skills

None.

## Functional Requirements Directory

| File | Requirement |
|------|------------|
| [req-001-group-store.md](requirements/req-001-group-store.md) | The group files and their updates on rename and remove |
| [req-002-group-command.md](requirements/req-002-group-command.md) | `ccl group` and its help pages |
| [req-003-open-group.md](requirements/req-003-open-group.md) | `ccl open --group` |

## Non-Functional Requirements

| ID | Category | Requirement | Target | Measurement |
|----|----------|------------|--------|-------------|
| NFR-001 | Quality | Coverage stays above the module gate | At least 80% | `scripts/coverage-gate.sh 80` |
| NFR-002 | Performance | `ccl group list` reads local files only | Under 1 second | The unit tests of the command |

## API and data summary

- Go: `Store.AddGroup`, `Store.Group`, `Store.Groups`, and `Store.RemoveGroup`.
- Data: `groups/{group}`, one project name per line. See the [migration proposal](../../src/projects/docs/migrations/proposed-project-groups.md).

## Units

| Unit | Work | Requirement |
|------|------|-------------|
| u1-group-store | The group store and the rename and remove updates | REQ-001 |
| u2-group-command | `ccl group`, its help pages, and tests | REQ-002 |
| u3-open-group | `ccl open --group`, its help page, and tests | REQ-003 |
| u4-living-docs | Component manifests and docs, the user guide, and the architecture records | all |

## Test impact

| Cause | Test | Unit |
|-------|------|------|
| Backlog entry id 0000118 | none found | u1 |
| New command | the help page tests in `src/cli/help_test.go` | u2 |
| Changed `ccl open` usage | `src/cli/open_test.go` | u3 |

## Branch-point reads

| File | Commit read | Unit |
|------|-------------|------|
| `src/projects/store.go` | 2d9d0e4 | u1 |
| `src/projects/group.go` | new | u1 |
| `src/cli/group.go` | new | u2 |
| `src/cli/help.go` | 0f5ed06 | u2, u3 |
| `src/cli/open.go` | aff0dd1 | u3 |
| `docs/user-guide.md` | 0f5ed06 | u4 |
| `docs/architecture-overview.md` | 0f5ed06 | u4 |
| `docs/decisions-index.md` | 0f5ed06 | u4 |
| `src/projects/component.yml` | 2d9d0e4 | u4 |
| `src/cli/component.yml` | 0f5ed06 | u4 |
| `src/projects/docs/data-contract.md` | 2d9d0e4 | u4 |
| `src/projects/docs/interface-contract.md` | 0f5ed06 | u4 |
| `src/cli/docs/interface-contract.md` | 0f5ed06 | u4 |

## Concurrency plan

| Unit | Depends on | Writes | Batch | Sequential reason | Shared resources |
|------|-----------|--------|-------|-------------------|------------------|
| u1 | none | `src/projects/group.go`, `src/projects/group_test.go`, `src/projects/store.go` | 1 | u2 and u3 call the store | none |
| u2 | u1 | `src/cli/group.go`, `src/cli/group_test.go`, `src/cli/help.go` | 2 | u3 edits `help.go` too | none |
| u3 | u1, u2 | `src/cli/open.go`, `src/cli/open_group_test.go`, `src/cli/help.go` | 3 | it shares `help.go` with u2 | none |
| u4 | u1, u2, u3 | `docs/user-guide.md`, `docs/architecture-overview.md`, `docs/decisions-index.md`, and the `component.yml` and docs of `projects` and `cli` | 4 | it describes the finished behaviour | none |

## Assumptions

| ID | Assumption | Impact if Wrong |
|----|-----------|----------------|
| A-001 | Removing and adding a group is enough to change it | A later step adds an edit command |

## Open Questions

None.
