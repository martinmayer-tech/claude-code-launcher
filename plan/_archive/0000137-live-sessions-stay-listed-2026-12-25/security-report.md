# Security Report - Live sessions stay listed

**Skill:** validate-and-accept
**Feature:** 0000137-live-sessions-stay-listed
**Version:** 0.36.6

> It is advisory - the review makes no code changes. All findings require human review before action.

## Summary

**Overall Risk Assessment:** low
**Components Reviewed:** registry, cli
**Review Scope:** code review, dependency audit

## Findings

| ID | Severity | Category | Component | Description | Recommendation | Status |
|----|----------|----------|-----------|-------------|----------------|--------|
| S-001 | informational | data-exposure | registry | `returnOnlyLatest` in `src/registry/reconcile.go` reads only values that `Reconcile` already holds. It adds no process call, file read, or input. | none | mitigated |
| S-002 | low | config | registry | A local user who writes a session file under `~/.claude/sessions` can make an exited row read `running`. That user already owns the data folder. | none | accepted |
| S-003 | informational | data-exposure | cli | `TestMain` in `src/cli/main_test.go` moves `HOME`, so the tests no longer read or write the real ccl data. | none | mitigated |

## Dependency Audit

| Package | Current Version | Known CVEs | Severity | Action Required |
|---------|----------------|------------|----------|----------------|
| Go standard library | go 1.27.5 | none (`govulncheck ./...`) | none | none |

## Threat Model

| Threat | Attack Vector | Affected Component | Likelihood | Impact | Existing Mitigation | Gap |
|--------|--------------|-------------------|------------|--------|--------------------|----|
| A forged session file revives a row | A local write to `~/.claude/sessions/{pid}.json` | registry | low | low | The file's pid must be alive and run claude on the row's tty | none |

## Risk register cross-reference

- R-001: mitigated. The row with the latest `updatedAt` returns, and a live row keeps the id.
- R-002: mitigated. The real checksum stayed the same across `go test -race ./...`.
- R-003: mitigated. The full suite passed under the temporary `HOME`.

## Recommendations

1. none
