# Security Report - Project names from the path

**Skill:** [validate-and-accept](../../../ravintio-zero/skills/ravintio-validate-and-accept/SKILL.md)
**Feature:** 0000090-project-names-from-path
**Version:** 0.26.0

> The review is advisory. All findings need human review before action.

## Summary

**Overall Risk Assessment:** low
**Components Reviewed:** projects, cli, tui
**Review Scope:** code review, dependency audit

## Findings

| ID | Severity | Category | Component | Description | Recommendation | Status |
|----|----------|----------|-----------|-------------|----------------|--------|
| S-001 | low | data-exposure | cli | `src/cli/project.go` `runProjectRoot` prints the stored path as text. A folder name with control characters reaches the terminal. Only the local user writes the `root` file, which has mode `0600`. | Quote control characters if another process ever writes the file | open |
| S-002 | informational | config | projects | `src/projects/root.go` `Root` trims spaces, so a folder whose name ends in a space reads back shorter. The default name then falls back to the folder name. | None needed | accepted |

## Checks without findings

- Injection and path traversal: `src/cli/project.go` `addProject` builds the default name, and `Store.Add` applies the name rule before any path join. `DefaultName` in `src/projects/root.go` never returns `.` or `..` from a relative path.
- Credentials: the diff holds none.
- Network: the diff adds no network call and no process.

## Dependency Audit

| Package | Current Version | Known CVEs | Severity | Action Required |
|---------|----------------|------------|----------|----------------|
| No new module. `go.mod` is unchanged. | n/a | `govulncheck ./...` finds none | low | none |

## Risk register cross-reference

| Risk | State |
|------|-------|
| R-001 two folders give one name | mitigated by `Store.Add`, which refuses a taken name |
| R-002 invalid joined name | mitigated, and the error points to `--name` |
| R-003 a script relies on the old default | accepted, and the changelog states the new rule |
| A-001 path case differs | open, and the add then uses the folder name |

## Recommendations

1. The release needs no action.
