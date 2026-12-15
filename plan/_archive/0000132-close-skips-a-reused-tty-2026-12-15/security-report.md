# Security Report - Close skips a reused tty

**Feature:** 0000132-close-skips-a-reused-tty
**Version:** 0.36.1

## Summary

**Overall Risk Assessment:** low
**Components Reviewed:** sessions
**Review Scope:** code review, dependency audit

## Findings

| ID | Severity | Category | Component | Description | Recommendation | Status |
|----|----------|----------|-----------|-------------|----------------|--------|
| S-001 | low | data-exposure | sessions | Before this change, `ccl close` on an exited entry could close an unrelated shell window on a reused tty (`src/sessions/close.go`, `findWindow`) | Skip the tty match for an exited entry | mitigated |

## Dependency Audit

| Package | Current Version | Known CVEs | Severity | Action Required |
|---------|-----------------|------------|----------|-----------------|
| none added | none | none | low | none |

`govulncheck ./...` reports no vulnerabilities.

## Threat Model

| Threat | Attack Vector | Affected Component | Likelihood | Impact | Existing Mitigation | Gap |
|--------|---------------|--------------------|------------|--------|---------------------|-----|
| A close acts on a window that the entry does not own | A reused tty name after a reboot | sessions | low | low | The title and window id must name the session | none |

R-001 and R-002 in the risk register stay open at low.

## Recommendations

1. none
