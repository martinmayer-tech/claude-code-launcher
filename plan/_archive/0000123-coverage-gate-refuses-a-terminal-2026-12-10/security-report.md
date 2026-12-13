# Security Report - Coverage gate refuses a terminal

**Feature:** 0000123-coverage-gate-refuses-a-terminal
**Version:** 0.32.2

## Summary

**Overall Risk Assessment:** low
**Components Reviewed:** cli
**Review Scope:** code review

## Findings

| ID | Severity | Category | Component | Description | Recommendation | Status |
|----|----------|----------|-----------|-------------|----------------|--------|
| S-001 | informational | injection | cli | `scripts/coverage-gate.sh` prints a fixed usage string and reads no new input | none | mitigated |

## Dependency Audit

| Package | Current Version | Known CVEs | Severity | Action Required |
|---------|-----------------|------------|----------|-----------------|
| none added | none | none | low | none |

## Threat Model

| Threat | Attack Vector | Affected Component | Likelihood | Impact | Existing Mitigation | Gap |
|--------|---------------|--------------------|------------|--------|---------------------|-----|
| A gate that passes without a report | A call with no pipe | cli | low | low | A terminal call exits 2, which fails the caller | none |

R-001 in the risk register stays open at low: the test skips outside macOS, and CI runs the Go tests on macOS.

## Recommendations

1. none
