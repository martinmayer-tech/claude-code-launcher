# Security Report - Scheduled vulnerability check

**Feature:** 0000134-scheduled-vulnerability-check
**Version:** 0.36.1

> It is advisory. The review makes no code changes.

## Summary

**Overall Risk Assessment:** low
**Components Reviewed:** cli (test only), `.github/workflows/govulncheck.yml`
**Review Scope:** code review and dependency audit

## Findings

| ID | Severity | Category | Component | Description | Recommendation | Status |
|----|----------|----------|-----------|-------------|----------------|--------|
| S-001 | informational | config | `.github/workflows/govulncheck.yml` | The workflow requests `contents: read` only and pins both actions by commit. | None. | mitigated |
| S-002 | low | dependency | `.github/workflows/govulncheck.yml` | `govulncheck@v1.10.0` installs from the module proxy at run time. | Keep the version pin. | accepted |

## Dependency Audit

| Package | Current Version | Known CVEs | Severity | Action Required |
|---------|----------------|------------|----------|----------------|
| `golang.org/x/vuln/cmd/govulncheck` | v1.10.0 | none | low | accept-risk |

## Threat Model

| Threat | Attack Vector | Affected Component | Likelihood | Impact | Existing Mitigation | Gap |
|--------|--------------|-------------------|------------|--------|--------------------|----|
| A pull request edits the workflow to run hostile code | Pull request from a fork | workflow | low | low | Read-only token, no secrets, `persist-credentials: false` | none |

## Recommendations

1. None.
