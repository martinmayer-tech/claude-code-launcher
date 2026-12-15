# Security Report - Resumed sessions show once

**Feature:** 0000130-resumed-sessions-show-once
**Version:** 0.36.1

## Summary

**Overall Risk Assessment:** low
**Components Reviewed:** registry
**Review Scope:** code review

## Findings

| ID | Severity | Category | Component | Description | Recommendation | Status |
|----|----------|----------|-----------|-------------|----------------|--------|
| S-001 | informational | injection | registry | `src/registry/probe.go` passes the pid to `ps` as one integer argument with no shell, and rejects a pid of 0 or less | none | mitigated |
| S-002 | low | data exposure | registry | The probe reads the command line of a process that a session file names. The registry uses it to test for claude and never stores or prints it | none | mitigated |

## Dependency Audit

| Package | Current Version | Known CVEs | Severity | Action Required |
|---------|-----------------|------------|----------|-----------------|
| none added | none | none | low | none |

## Threat Model

| Threat | Attack Vector | Affected Component | Likelihood | Impact | Existing Mitigation | Gap |
|--------|---------------|--------------------|------------|--------|---------------------|-----|
| A forged session file takes over a row's id | A file in `~/.claude/sessions` with a pid on a live row's tty | registry | low | low | The folder belongs to the user, and the pid must run claude on that tty | none |

R-001 in the risk register stays open at low: a claude started later on a live row's tty takes that row's id.

## Recommendations

1. none
