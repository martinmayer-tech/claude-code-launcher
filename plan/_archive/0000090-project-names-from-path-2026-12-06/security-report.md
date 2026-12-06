# Security Report - Project names from the path

**Feature:** 0000090-project-names-from-path

## Summary

**Overall Risk Assessment:** low
**Components Reviewed:** projects, cli, tui
**Review Scope:** code review and dependency audit

## Findings

| ID | Severity | Category | Component | Description | Recommendation | Status |
|----|----------|----------|-----------|-------------|----------------|--------|
| S-001 | low | injection | cli | `src/cli/project.go` prints the projects folder as stored. A folder name with terminal control characters reaches the terminal. `src/projects/root.go` rejects only line breaks. | Strip control characters from printed paths | accepted: the user chooses the folder |
| S-002 | informational | injection | projects | `src/projects/root.go` builds a name from path parts. `addProject` in `src/cli/project.go` checks it with `ValidName` before any path join. | none | mitigated |

## Dependency Audit

| Package | Current Version | Known CVEs | Severity | Action Required |
|---------|----------------|------------|----------|----------------|
| Go modules in `go.mod` | unchanged | none found by `govulncheck` | low | none |

## Threat Model

| Threat | Attack Vector | Affected Component | Likelihood | Impact | Existing Mitigation | Gap |
|--------|--------------|-------------------|------------|--------|--------------------|----|
| A name escapes the projects data folder | A crafted folder path | projects | low | medium | `ValidName` rejects separators, `.`, and `..` | none |

## Risk register check

- R-001 (old default name): accepted. `--name` keeps the old name.
- R-002 (unsafe path part): mitigated, see S-002.

## Recommendations

1. Filter control characters if `ccl` ever adds folders that the user did not pick.
