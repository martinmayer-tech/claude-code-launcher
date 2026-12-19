# Security Report - Restart mark survives a failed check

**Feature:** 0000131-restart-mark-survives-a-failed-check
**Version:** 0.36.4

## Summary

**Overall Risk Assessment:** low
**Components Reviewed:** registry
**Review Scope:** code review, dependency audit

## Findings

| ID | Severity | Category | Component | Description | Recommendation | Status |
|----|----------|----------|-----------|-------------|----------------|--------|
| S-001 | low | data-exposure | registry | A row that never ran could gain `endedAtRestart` and then reopen through `ccl restart` (`src/registry/reconcile.go`, `Reconcile`) | The mark needs an `updatedAt` before the boot, so only a row idle since before the boot gains it | accepted |

## Dependency Audit

| Package | Current Version | Known CVEs | Severity | Action Required |
|---------|-----------------|------------|----------|-----------------|
| none added | none | none | low | none |

`govulncheck ./...` reports no vulnerabilities.

## Threat Model

| Threat | Attack Vector | Affected Component | Likelihood | Impact | Existing Mitigation | Gap |
|--------|---------------|--------------------|------------|--------|---------------------|-----|
| A restart reopens a session that never ran | A row stuck on `unknown` since before a boot | registry | low | low | `ccl restart` reopens only rows with the mark and a session id | none |

R-001 and R-002 in the risk register stay open at low.

## Recommendations

1. none
