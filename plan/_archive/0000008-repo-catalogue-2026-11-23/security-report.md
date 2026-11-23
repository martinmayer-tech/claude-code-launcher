# Security Report - Repo catalogue

**Skill:** [validate-and-accept](../../ravintio-zero/skills/ravintio-validate-and-accept/SKILL.md)
**Feature:** 0000008-repo-catalogue
**Version:** 0.2.0

> It is advisory. The review makes no code changes.

## Summary

**Overall Risk Assessment:** low
**Components Reviewed:** repos, cli
**Review Scope:** code review, dependency audit

## Findings

| ID | Severity | Category | Component | Description | Recommendation | Status |
|----|----------|----------|-----------|-------------|----------------|--------|
| S-001 | informational | injection | repos | `Resolve` in `src/repos/resolve.go` checks the query against `ValidName` first. It never joins a query to a path, so `../x` cannot reach another folder. | None. | mitigated |
| S-002 | informational | data-exposure | cli | The ambiguous error in `src/repos/resolve.go` prints each candidate path. The paths belong to the local user and go to stderr only. | None. | accepted |
| S-003 | low | config | repos | An alias in `~/.ccl/repos.json` can point outside every root, by design. `Load` in `src/repos/config.go` requires an absolute path and `Scan` requires `.git` there. | Step 5 opens a session in the resolved path, so the operator controls the config file. Keep its mode at 0600. | accepted |
| S-004 | informational | injection | repos | `CCL_ROOTS` is read from the environment in `src/repos/config.go`. A user who controls the environment already controls the process. | None. | accepted |
| S-005 | informational | data-exposure | repos | A `.` or `..` name matches the character rule. `ValidName` in `src/repos/names.go` rejects both. | None. | mitigated |

## Dependency Audit

| Package | Current Version | Known CVEs | Severity | Action Required |
|---------|----------------|------------|----------|----------------|
| Go standard library | go 1.27 | none (`govulncheck ./...` found none) | low | accept-risk |

The module holds no third-party dependency.

## Threat Model

| Threat | Attack Vector | Affected Component | Likelihood | Impact | Existing Mitigation | Gap |
|--------|--------------|-------------------|------------|--------|--------------------|----|
| A name opens the wrong repo | A short prefix that matches two repos | repos | medium | medium | Resolution fails on an ambiguous prefix and names each candidate. Tests cover it. | none |
| A name escapes the roots | A query such as `../x` | repos | low | high | The name rule rejects separators, and resolution never joins a name to a path. | none |
| A hostile config file | A file with an alias to a sensitive folder | repos | low | low | The alias must hold `.git`. The file belongs to the local user. | none |

## Recommendations

1. None before release. Step 5 keeps the rule that it opens only a path that `repos.Resolve` returns.

Risk register cross-check: code and tests mitigate R-001 and R-002. Errors that name the file mitigate R-003. The register accepts R-004.
