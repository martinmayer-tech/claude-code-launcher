# Security Report - 0000051-remove-repo-search

**Skill:** [validate-and-accept](../../ravintio-zero/skills/ravintio-validate-and-accept/SKILL.md)
**Feature:** 0000051-remove-repo-search
**Version:** 0.15.0

> The review is advisory. It makes no code changes.

## Summary

**Overall Risk Assessment:** low
**Components Reviewed:** cli, projects, resume, sessions
**Review Scope:** code review, dependency audit

## Findings

| ID | Severity | Category | Component | Description | Recommendation | Status |
|----|----------|----------|-----------|-------------|----------------|--------|
| S-001 | informational | injection | cli | `src/cli/open.go` and `src/cli/resume.go` take a project name only. `projects.ValidName` allows only letters, digits, `.`, `_`, and `-`, and rejects `.` and `..`, before any path join. Tests `TestReq001*` cover each case. | none | mitigated |
| S-002 | informational | data-exposure | cli | The step removes the only read of `~/.ccl/repos.json` and the `CCL_ROOTS` variable. A guard test fails if any shipped file names `.ccl`. | none | mitigated |
| S-003 | low | config | hub | The hub allowlist in `src/hub/files.go` no longer lists a `repos` rule. The change narrows the allowlist. | none | mitigated |

## Dependency Audit

| Package | Current Version | Known CVEs | Severity | Action Required |
|---------|----------------|------------|----------|----------------|
| Go standard library only | go.mod | none (`govulncheck ./...`: no vulnerabilities) | none | none |

## Threat Model

| Threat | Attack Vector | Affected Component | Likelihood | Impact | Existing Mitigation | Gap |
|--------|--------------|-------------------|------------|--------|--------------------|----|
| A crafted name escapes the project folder | `ccl open ../x` | cli | low | medium | The name rule runs before the lookup | none |
| R-1 in design.md: a script that calls `ccl repos` breaks | A removed command | cli | low | low | The changelog carries `Breaking:` | none |

## Recommendations

1. None. No critical or high finding is open.
