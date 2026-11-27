# Security Report - Launcher cleanup and doctor auth detail

**Skill:** [validate-and-accept](../skills/ravintio-validate-and-accept/SKILL.md)
**Feature:** 0000054-launcher-cleanup
**Version:** 0.12.5

> It is advisory - the review makes no code changes. All findings require human review before action.

## Summary

**Overall Risk Assessment:** low
**Components Reviewed:** terminal, sessions, cli
**Review Scope:** code review, dependency audit

## Findings

| ID | Severity | Category | Component | Description | Recommendation | Status |
|----|----------|----------|-----------|-------------|----------------|--------|
| S-001 | informational | injection | terminal | `PruneLaunchers` in `src/terminal/prune.go` builds paths only from `os.ReadDir` names that match `launcher-{uuid}.sh` with a valid uuid, so no input reaches a path. | None. | mitigated |
| S-002 | informational | config | terminal | The prune calls `os.Lstat` and skips any entry that is not a regular file, so a symlink in the folder is never followed or removed. `TestReq001PruneLaunchersSkipsSymlinkAndMissingDir` covers it. | None. | mitigated |
| S-003 | informational | data-exposure | cli | `claudeAuth` in `src/cli/doctor_checks.go` reads only `loggedIn` and `authMethod`. The email and organisation never reach the output. | None. | mitigated |
| S-004 | low | config | sessions | A race between `ccl open` and a prune could remove a launcher before Terminal starts it. The one-minute grace in `src/sessions/prune.go` and the failed-list rule limit it. | Accept. | accepted |

## Dependency Audit

| Package | Current Version | Known CVEs | Severity | Action Required |
|---------|----------------|------------|----------|----------------|
| none added | n/a | none | n/a | none |

`govulncheck ./...` reports no vulnerabilities.

## Threat Model

| Threat | Attack Vector | Affected Component | Likelihood | Impact | Existing Mitigation | Gap |
|--------|--------------|-------------------|------------|--------|--------------------|----|
| Removal of a file outside the launcher folder | A symlink or a crafted file name in the folder | terminal | low | high | Exact name match, uuid check, regular-file check | none |

## Recommendations

1. None. No critical or high finding remains open.
